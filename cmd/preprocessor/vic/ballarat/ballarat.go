package ballarat

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"bin-time-crawler/cmd/preprocessor/framework"
	"bin-time-crawler/internal/infrastructure/crawling/registry"
)

const (
	councilID         = "ballarat-city"
	rawInputFilename  = "waste-collection-days.json"
	outputFilename    = "waste-collection-days.jsonl"
	cacheFilename     = councilID + "-geocode-cache.json"
	stateFilename     = councilID + "-preprocessor-state.json"
	defaultStateLower = "vic"
)

type Preprocessor struct{}

func New() framework.Preprocessor {
	return &Preprocessor{}
}

func (p *Preprocessor) ID() string {
	return councilID
}

func (p *Preprocessor) Run(ctx context.Context, cfg framework.Config, council registry.CouncilResources) error {
	if council.ID != councilID {
		return fmt.Errorf("ballarat: unexpected council id %q", council.ID)
	}

	stateDir := strings.ToLower(council.State)
	if stateDir == "" {
		stateDir = defaultStateLower
	}

	cacheRoot := cfg.CacheRoot
	if cacheRoot == "" {
		cacheRoot = filepath.Join(cfg.DataRoot, "cache")
	}

	stateRoot := cfg.StateRoot
	if stateRoot == "" {
		stateRoot = filepath.Join(cfg.DataRoot, "state")
	}

	outputRoot := cfg.OutputRoot
	if outputRoot == "" {
		outputRoot = cfg.DataRoot
	}

	inputPath := filepath.Join(cfg.DataRoot, stateDir, council.ID, rawInputFilename)
	outputPath := filepath.Join(outputRoot, stateDir, council.ID, outputFilename)
	cachePath := filepath.Join(cacheRoot, cacheFilename)
	statePath := filepath.Join(stateRoot, stateFilename)

	cache, err := loadGeocodeCache(cachePath)
	if err != nil {
		return fmt.Errorf("ballarat: load cache: %w", err)
	}

	state, err := loadStateStore(statePath)
	if err != nil {
		return fmt.Errorf("ballarat: load state: %w", err)
	}

	processor := &Processor{
		cfg: ProcessorConfig{
			InputPath:      inputPath,
			OutputPath:     outputPath,
			CachePath:      cachePath,
			StatePath:      statePath,
			BaseURL:        cfg.GeocodeBaseURL,
			SearchLimit:    cfg.SearchLimit,
			RequestTimeout: cfg.RequestTimeout,
		},
		client: &http.Client{Timeout: cfg.RequestTimeout},
		cache:  cache,
		state:  state,
	}

	return processor.Run(ctx)
}

type ProcessorConfig struct {
	InputPath      string
	OutputPath     string
	CachePath      string
	StatePath      string
	BaseURL        string
	SearchLimit    int
	RequestTimeout time.Duration
}

type Processor struct {
	cfg    ProcessorConfig
	client *http.Client
	cache  *GeocodeCache
	state  *StateStore
}

func (p *Processor) Run(ctx context.Context) error {
	inFile, err := os.Open(p.cfg.InputPath)
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer inFile.Close()

	if err := os.MkdirAll(filepath.Dir(p.cfg.OutputPath), 0o755); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("ensure output dir: %w", err)
	}

	outputFlags := os.O_CREATE | os.O_WRONLY
	if p.state != nil && p.state.HasEntries() {
		outputFlags |= os.O_APPEND
	} else {
		outputFlags |= os.O_TRUNC
	}

	outFile, err := os.OpenFile(p.cfg.OutputPath, outputFlags, 0o644)
	if err != nil {
		return fmt.Errorf("open output: %w", err)
	}
	defer func() {
		if cerr := outFile.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	decoder := json.NewDecoder(bufio.NewReader(inFile))
	writer := bufio.NewWriter(outFile)
	defer writer.Flush()

	if err := expectJSONToken(decoder, '['); err != nil {
		return err
	}

	for decoder.More() {
		record, err := decodeRecord(decoder)
		if err != nil {
			return err
		}

		propNum := getString(record, "propnum")
		address := getString(record, "address")

		cacheKey, keyErr := p.recordKey(propNum, address)
		if keyErr != nil {
			fmt.Fprintf(os.Stderr, "geocode warning for record: %v\n", keyErr)
			record["latitude"] = nil
			record["longitude"] = nil
			if err := p.writeRecord(writer, record); err != nil {
				return err
			}
			continue
		}

		if p.state != nil && p.state.HasProcessed(cacheKey) {
			continue
		}

		lat, lng, found, geoErr := p.resolveLatLong(ctx, cacheKey, address)
		if geoErr != nil {
			fmt.Fprintf(os.Stderr, "geocode warning for %q: %v\n", propNum, geoErr)
		}

		if found {
			record["latitude"] = lat
			record["longitude"] = lng
		} else {
			record["latitude"] = nil
			record["longitude"] = nil
		}

		if err := p.writeRecord(writer, record); err != nil {
			return err
		}

		if p.state != nil {
			if err := p.state.MarkProcessed(cacheKey); err != nil {
				return fmt.Errorf("persist state: %w", err)
			}
		}
	}

	if err := expectJSONToken(decoder, ']'); err != nil {
		return err
	}

	if err := writer.Flush(); err != nil {
		return fmt.Errorf("flush output: %w", err)
	}

	if err := p.cache.Save(); err != nil {
		return fmt.Errorf("persist cache: %w", err)
	}

	if p.state != nil {
		if err := p.state.Save(); err != nil {
			return fmt.Errorf("persist state: %w", err)
		}
	}

	return nil
}

type StateStore struct {
	Path      string
	Processed map[string]bool
}

func loadStateStore(path string) (*StateStore, error) {
	store := &StateStore{Path: path, Processed: make(map[string]bool)}
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return store, nil
		}
		return nil, fmt.Errorf("open state: %w", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&store.Processed); err != nil {
		return nil, fmt.Errorf("decode state: %w", err)
	}
	return store, nil
}

func (s *StateStore) HasEntries() bool {
	return s != nil && len(s.Processed) > 0
}

func (s *StateStore) HasProcessed(key string) bool {
	if s == nil {
		return false
	}
	return s.Processed[key]
}

func (s *StateStore) MarkProcessed(key string) error {
	if s.Processed == nil {
		s.Processed = make(map[string]bool)
	}
	s.Processed[key] = true
	return s.Save()
}

func (s *StateStore) Save() error {
	if s == nil {
		return nil
	}
	if s.Path == "" {
		return errors.New("state path not configured")
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("ensure state dir: %w", err)
	}
	payload, err := json.MarshalIndent(s.Processed, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal state: %w", err)
	}
	tmpPath := s.Path + ".tmp"
	if err := os.WriteFile(tmpPath, payload, 0o644); err != nil {
		return fmt.Errorf("write temp state file: %w", err)
	}
	if err := os.Rename(tmpPath, s.Path); err != nil {
		if removeErr := os.Remove(s.Path); removeErr == nil {
			if err2 := os.Rename(tmpPath, s.Path); err2 == nil {
				return nil
			}
		}
		_ = os.Remove(tmpPath)
		return fmt.Errorf("replace state file: %w", err)
	}
	return nil
}

func (p *Processor) recordKey(propNum, address string) (string, error) {
	cacheKey := strings.TrimSpace(propNum)
	if cacheKey == "" {
		cacheKey = strings.TrimSpace(address)
	}
	if cacheKey == "" {
		return "", errors.New("record missing both propnum and address")
	}
	return cacheKey, nil
}

func (p *Processor) writeRecord(writer *bufio.Writer, record map[string]any) error {
	line, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("marshal record: %w", err)
	}
	if _, err := writer.Write(line); err != nil {
		return fmt.Errorf("write record: %w", err)
	}
	if err := writer.WriteByte('\n'); err != nil {
		return fmt.Errorf("write newline: %w", err)
	}
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("flush writer: %w", err)
	}
	return nil
}

func expectJSONToken(decoder *json.Decoder, expected rune) error {
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("read JSON token: %w", err)
	}
	delim, ok := token.(json.Delim)
	if !ok || rune(delim) != expected {
		return fmt.Errorf("expected JSON %q delimiter", string(expected))
	}
	return nil
}

func decodeRecord(decoder *json.Decoder) (map[string]any, error) {
	var record map[string]any
	if err := decoder.Decode(&record); err != nil {
		return nil, fmt.Errorf("decode record: %w", err)
	}
	return record, nil
}

func getString(record map[string]any, key string) string {
	value, ok := record[key]
	if !ok {
		return ""
	}
	if s, ok := value.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", value)
}

func (p *Processor) resolveLatLong(ctx context.Context, cacheKey, address string) (float64, float64, bool, error) {
	if cached, ok := p.cache.Get(cacheKey); ok {
		if cached.Found {
			return cached.Latitude, cached.Longitude, true, nil
		}
		return 0, 0, false, nil
	}

	trimmedAddress := strings.TrimSpace(address)
	if trimmedAddress == "" {
		_ = p.cache.Set(cacheKey, CachedGeocode{Found: false})
		return 0, 0, false, errors.New("address empty")
	}

	candidates, err := p.searchAddress(ctx, trimmedAddress)
	if err != nil {
		return 0, 0, false, err
	}
	if len(candidates) == 0 {
		_ = p.cache.Set(cacheKey, CachedGeocode{Found: false})
		return 0, 0, false, fmt.Errorf("no candidates returned for address %q", trimmedAddress)
	}

	resolutions, err := p.lookupCandidateDetails(ctx, candidates)
	if err != nil {
		return 0, 0, false, err
	}

	lat, lng, found := selectBestLatLong(resolutions)
	if err := p.cache.Set(cacheKey, CachedGeocode{Latitude: lat, Longitude: lng, Found: found}); err != nil {
		return lat, lng, found, fmt.Errorf("update cache: %w", err)
	}

	if found {
		return lat, lng, true, nil
	}

	return 0, 0, false, fmt.Errorf("no lat/long found for address %q", trimmedAddress)
}

func (p *Processor) searchAddress(ctx context.Context, address string) ([]SearchCandidate, error) {
	v := url.Values{}
	v.Set("q", address)
	if p.cfg.SearchLimit > 0 {
		v.Set("limit", strconv.Itoa(p.cfg.SearchLimit))
	}

	endpoint := fmt.Sprintf("%s/addresses/search?%s", p.cfg.BaseURL, v.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build search request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("perform search request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("search request failed: status=%d body=%s", resp.StatusCode, string(body))
	}

	var candidates []SearchCandidate
	if err := json.NewDecoder(resp.Body).Decode(&candidates); err != nil {
		return nil, fmt.Errorf("decode search response: %w", err)
	}
	return candidates, nil
}

func (p *Processor) lookupCandidateDetails(ctx context.Context, candidates []SearchCandidate) ([]candidateResolution, error) {
	seen := make(map[string]struct{}, len(candidates))
	resolutions := make([]candidateResolution, 0, len(candidates))

	for _, candidate := range candidates {
		candidate := candidate
		if candidate.ID == "" {
			continue
		}
		if _, exists := seen[candidate.ID]; exists {
			continue
		}
		seen[candidate.ID] = struct{}{}

		detail, err := p.fetchAddressDetail(ctx, candidate.ID)
		if err != nil {
			return nil, fmt.Errorf("fetch address detail for %q: %w", candidate.ID, err)
		}
		resolutions = append(resolutions, candidateResolution{Candidate: candidate, Detail: detail})
	}

	return resolutions, nil
}

func (p *Processor) fetchAddressDetail(ctx context.Context, id string) (AddressDetail, error) {
	endpoint := fmt.Sprintf("%s/addresses/%s", p.cfg.BaseURL, url.PathEscape(id))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return AddressDetail{}, fmt.Errorf("build detail request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return AddressDetail{}, fmt.Errorf("perform detail request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return AddressDetail{}, fmt.Errorf("detail request failed: status=%d body=%s", resp.StatusCode, string(body))
	}

	var detail AddressDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return AddressDetail{}, fmt.Errorf("decode detail response: %w", err)
	}
	return detail, nil
}

func selectBestLatLong(resolutions []candidateResolution) (float64, float64, bool) {
	type latLngKey struct {
		lat float64
		lng float64
	}

	counts := make(map[latLngKey]int)
	bestScoreByKey := make(map[latLngKey]float64)

	for _, res := range resolutions {
		if res.Detail.Latitude == nil || res.Detail.Longitude == nil {
			continue
		}
		key := latLngKey{lat: *res.Detail.Latitude, lng: *res.Detail.Longitude}
		counts[key]++
		if res.Candidate.Score > bestScoreByKey[key] {
			bestScoreByKey[key] = res.Candidate.Score
		}
	}

	if len(counts) == 0 {
		return 0, 0, false
	}

	var (
		chosenKey   latLngKey
		chosenCount int
		chosenScore float64
		first       = true
	)

	for key, count := range counts {
		score := bestScoreByKey[key]
		if first || count > chosenCount || (count == chosenCount && score > chosenScore) {
			chosenKey = key
			chosenCount = count
			chosenScore = score
			first = false
		}
	}

	return chosenKey.lat, chosenKey.lng, true
}

type SearchCandidate struct {
	ID          string  `json:"id"`
	DisplayLine string  `json:"displayLine"`
	Locality    string  `json:"locality"`
	State       string  `json:"state"`
	Postcode    string  `json:"postcode"`
	Score       float64 `json:"score"`
}

type AddressDetail struct {
	ID        string   `json:"id"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type candidateResolution struct {
	Candidate SearchCandidate
	Detail    AddressDetail
}

type GeocodeCache struct {
	Path string
	Data map[string]CachedGeocode
}

type CachedGeocode struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Found     bool    `json:"found"`
}

func loadGeocodeCache(path string) (*GeocodeCache, error) {
	cache := &GeocodeCache{Path: path, Data: make(map[string]CachedGeocode)}
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cache, nil
		}
		return nil, fmt.Errorf("open cache: %w", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cache.Data); err != nil {
		return nil, fmt.Errorf("decode cache: %w", err)
	}
	return cache, nil
}

func (c *GeocodeCache) Get(key string) (CachedGeocode, bool) {
	result, ok := c.Data[key]
	return result, ok
}

func (c *GeocodeCache) Set(key string, value CachedGeocode) error {
	if c.Data == nil {
		c.Data = make(map[string]CachedGeocode)
	}
	c.Data[key] = value
	return c.Save()
}

func (c *GeocodeCache) Save() error {
	if c.Path == "" {
		return errors.New("cache path not configured")
	}
	if err := os.MkdirAll(filepath.Dir(c.Path), 0o755); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("ensure cache dir: %w", err)
	}
	payload, err := json.MarshalIndent(c.Data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal cache: %w", err)
	}
	tmpPath := c.Path + ".tmp"
	if err := os.WriteFile(tmpPath, payload, 0o644); err != nil {
		return fmt.Errorf("write temp cache file: %w", err)
	}
	if err := os.Rename(tmpPath, c.Path); err != nil {
		if removeErr := os.Remove(c.Path); removeErr == nil {
			if err2 := os.Rename(tmpPath, c.Path); err2 == nil {
				return nil
			}
		}
		_ = os.Remove(tmpPath)
		return fmt.Errorf("replace cache file: %w", err)
	}
	return nil
}
