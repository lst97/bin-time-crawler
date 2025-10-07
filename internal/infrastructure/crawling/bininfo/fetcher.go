package bininfo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"golang.org/x/net/html"

	"bin-time-crawler/internal/infrastructure/crawling/registry"
	"bin-time-crawler/internal/infrastructure/logging"
)

// Fetcher downloads and parses bin information pages into structured payloads.
type Fetcher struct {
	client *http.Client
	logger *logging.Logger
}

// NewFetcher constructs a Fetcher using the provided HTTP client.
// If client is nil a default client is used.
func NewFetcher(client *http.Client, logger *logging.Logger) *Fetcher {
	if client == nil {
		client = &http.Client{}
	}

	return &Fetcher{client: client, logger: logger}
}

// Fetch retrieves bin information content for the given council resources.
// A partially populated payload may be returned together with an aggregated error.
func (f *Fetcher) Fetch(ctx context.Context, council registry.CouncilResources) (map[string]any, error) {
	payload := make(map[string]any)
	var combinedErr error

	if url := strings.TrimSpace(council.BinInfo.GeneralWaste); url != "" {
		if section, err := f.fetchBinType(ctx, url); err != nil {
			combinedErr = errors.Join(combinedErr, fmt.Errorf("generalWaste: %w", err))
		} else if len(section) > 0 {
			payload["generalWaste"] = section
		}
	}

	if url := strings.TrimSpace(council.BinInfo.Recycling); url != "" {
		if section, err := f.fetchBinType(ctx, url); err != nil {
			combinedErr = errors.Join(combinedErr, fmt.Errorf("recycling: %w", err))
		} else if len(section) > 0 {
			payload["recycling"] = section
		}
	}

	if url := strings.TrimSpace(council.BinInfo.GreenCompost); url != "" {
		if section, err := f.fetchBinType(ctx, url); err != nil {
			combinedErr = errors.Join(combinedErr, fmt.Errorf("greenCompost: %w", err))
		} else if len(section) > 0 {
			payload["greenCompost"] = section
		}
	}

	if url := strings.TrimSpace(council.BinInfo.HardRubbish); url != "" {
		if section, err := f.fetchHardRubbish(ctx, url); err != nil {
			combinedErr = errors.Join(combinedErr, fmt.Errorf("hardRubbish: %w", err))
		} else if len(section) > 0 {
			payload["hardRubbishService"] = section
		}
	}

	return payload, combinedErr
}

func (f *Fetcher) fetchBinType(ctx context.Context, url string) (map[string]any, error) {
	body, err := f.get(ctx, url)
	if err != nil {
		return nil, err
	}

	texts, err := extractTextTokens(body)
	if err != nil {
		return nil, err
	}
	if len(texts) == 0 {
		return nil, fmt.Errorf("no content discovered")
	}

	titleIndex, title := pickBinTitle(texts)
	name, colour := parseNameAndColour(title)
	summary := pickSummary(texts, titleIndex+1)
	frequency := pickCollectionFrequency(texts, titleIndex+1)
	accepted, avoided := pickAcceptedAvoided(texts[titleIndex+1:])
	notes := pickNotes(texts[titleIndex+1:])

	section := map[string]any{
		"name":          name,
		"lidColour":     colour,
		"summary":       summary,
		"source":        url,
		"acceptedItems": accepted,
		"avoid":         avoided,
	}

	if frequency != "" {
		section["collectionFrequency"] = frequency
	}
	if len(notes) > 0 {
		section["notes"] = notes
	}

	return section, nil
}

func (f *Fetcher) fetchHardRubbish(ctx context.Context, url string) (map[string]any, error) {
	body, err := f.get(ctx, url)
	if err != nil {
		return nil, err
	}

	texts, err := extractTextTokens(body)
	if err != nil {
		return nil, err
	}
	if len(texts) == 0 {
		return nil, fmt.Errorf("no content discovered")
	}

	summary := pickSummary(texts, 0)
	phone := pickPhone(texts)

	section := map[string]any{
		"summary":    summary,
		"bookingUrl": url,
		"source":     url,
	}
	if phone != "" {
		section["phone"] = phone
	}

	return section, nil
}

func (f *Fetcher) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; InfoHawkerAustralia/0.1; +https://info-hawker.com.au/bot-info")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-AU,en;q=0.9")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func extractTextTokens(htmlBytes []byte) ([]string, error) {
	tok := html.NewTokenizer(bytes.NewReader(htmlBytes))
	var tokens []string
	skipDepth := 0
	skipWithChildren := func(name string) bool {
		switch name {
		case "script", "style", "noscript", "svg", "head", "iframe":
			return true
		default:
			return false
		}
	}
	skipStandalone := func(name string) bool {
		switch name {
		case "meta", "link":
			return true
		default:
			return false
		}
	}

	for {
		switch tok.Next() {
		case html.ErrorToken:
			if errors.Is(tok.Err(), io.EOF) {
				return tokens, nil
			}
			return nil, tok.Err()
		case html.StartTagToken:
			tn, _ := tok.TagName()
			name := strings.ToLower(string(tn))
			if skipWithChildren(name) {
				skipDepth++
				continue
			}
			if skipStandalone(name) {
				continue
			}
		case html.EndTagToken:
			tn, _ := tok.TagName()
			name := strings.ToLower(string(tn))
			if skipWithChildren(name) && skipDepth > 0 {
				skipDepth--
			}
		case html.SelfClosingTagToken:
			tn, _ := tok.TagName()
			name := strings.ToLower(string(tn))
			if skipStandalone(name) {
				continue
			}
		case html.TextToken:
			if skipDepth > 0 {
				continue
			}
			text := normalizeWhitespace(html.UnescapeString(string(tok.Text())))
			if text != "" {
				tokens = append(tokens, text)
			}
		}
	}
}

func normalizeWhitespace(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return strings.Join(strings.Fields(s), " ")
}

func pickBinTitle(tokens []string) (int, string) {
	for idx, token := range tokens {
		text := normalizeWhitespace(token)
		if text == "" || isNoiseText(text) {
			continue
		}
		lower := strings.ToLower(text)
		if strings.Contains(lower, "bin") || strings.Contains(lower, "hard rubbish") || strings.Contains(lower, "branches") {
			return idx, text
		}
	}
	return 0, normalizeWhitespace(tokens[0])
}

func parseNameAndColour(title string) (string, string) {
	title = normalizeWhitespace(title)
	colour := ""
	name := title

	if idx := strings.LastIndex(title, "("); idx >= 0 && strings.HasSuffix(title, ")") {
		colour = normalizeWhitespace(strings.TrimSuffix(title[idx+1:], ")"))
		name = normalizeWhitespace(title[:idx])
	}

	return name, colour
}

func pickSummary(tokens []string, start int) string {
	if start < 0 {
		start = 0
	}
	for _, token := range tokens[start:] {
		text := normalizeWhitespace(token)
		if text == "" {
			continue
		}
		if isNoiseText(text) {
			continue
		}
		if len([]rune(text)) < 20 {
			continue
		}
		if strings.Contains(strings.ToLower(text), "collection") {
			continue
		}
		return text
	}
	return ""
}

func pickCollectionFrequency(tokens []string, start int) string {
	if start < 0 {
		start = 0
	}
	for _, token := range tokens[start:] {
		text := normalizeWhitespace(token)
		if text == "" {
			continue
		}
		lower := strings.ToLower(text)
		if strings.Contains(lower, "collected") || strings.Contains(lower, "collection") || strings.Contains(lower, "weekly") || strings.Contains(lower, "fortnight") {
			return text
		}
	}
	return ""
}

func pickAcceptedAvoided(tokens []string) ([]string, []string) {
	accepted := make([]string, 0)
	avoided := make([]string, 0)
	state := ""

	skip := func(text string) bool {
		lower := strings.ToLower(text)
		if lower == "yes" || lower == "no" {
			return true
		}
		if strings.HasPrefix(lower, "yes ") || strings.HasPrefix(lower, "no ") {
			return true
		}
		return false
	}

	appendItem := func(slice []string, item string) []string {
		item = normalizeWhitespace(strings.TrimPrefix(strings.TrimPrefix(item, "✔"), "✖"))
		if item == "" || skip(item) {
			return slice
		}
		return append(slice, item)
	}
	for _, token := range tokens {
		text := strings.TrimSpace(token)
		if text == "" {
			continue
		}

		switch {
		case text == "✔" || strings.HasPrefix(text, "✔ "):
			if len(text) > 1 {
				accepted = appendItem(accepted, text)
			}
			state = "accepted"
		case text == "✖" || strings.HasPrefix(text, "✖ "):
			if len(text) > 1 {
				avoided = appendItem(avoided, text)
			}
			state = "avoided"
		default:
			switch state {
			case "accepted":
				accepted = appendItem(accepted, text)
				state = ""
			case "avoided":
				avoided = appendItem(avoided, text)
				state = ""
			}
		}
	}

	return dedupe(accepted), dedupe(avoided)
}

func pickNotes(tokens []string) []string {
	notes := make([]string, 0)

	for _, token := range tokens {
		text := normalizeWhitespace(token)
		if text == "" {
			continue
		}
		lower := strings.ToLower(text)
		if isNoiseText(text) {
			continue
		}
		if strings.Contains(lower, "do not") || strings.Contains(lower, "remember") || strings.Contains(lower, "make sure") {
			notes = append(notes, text)
		}
	}

	return dedupe(notes)
}

func pickPhone(tokens []string) string {
	phonePattern := regexp.MustCompile(`\b0[0-9]{1,2}(?:\s?[0-9]{4}){2}\b`)

	for _, token := range tokens {
		text := normalizeWhitespace(token)
		if text == "" {
			continue
		}
		if phone := phonePattern.FindString(text); phone != "" {
			return phone
		}
	}
	return ""
}

func dedupe(values []string) []string {
	if len(values) == 0 {
		return values
	}

	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))

	for _, value := range values {
		key := strings.TrimSpace(value)
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, key)
	}

	return result
}

func isNoiseText(text string) bool {
	if text == "" {
		return true
	}
	lower := strings.ToLower(text)
	noiseFragments := []string{
		"__nr_require",
		"newrelic",
		"nreum",
		"window.",
		"function(",
		"document.",
		"nr-data.net",
		"javascript",
		"cookie",
		"subscribe",
	}
	for _, fragment := range noiseFragments {
		if strings.Contains(lower, fragment) {
			return true
		}
	}
	if strings.Count(text, ";") > 3 {
		return true
	}
	if len(text) > 400 {
		return true
	}
	return false
}
