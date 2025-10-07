package gleneira

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"bin-time-crawler/internal/infrastructure/validation"
)

// fetchDatasets retrieves all configured datasets for Glen Eira.
func (c *Crawler) fetchDatasets(ctx context.Context) (map[string]GeoJSONCollection, error) {
	collections := make(map[string]GeoJSONCollection, len(datasetConfigs))

	for _, cfg := range datasetConfigs {
		collection, err := c.fetchDataset(ctx, cfg.Schema)
		if err != nil {
			return nil, fmt.Errorf("fetch %s dataset: %w", cfg.Key, err)
		}
		collections[cfg.Key] = collection
	}

	return collections, nil
}

// fetchDataset retrieves and validates a dataset according to the provided schema definition.
func (c *Crawler) fetchDataset(ctx context.Context, schema datasetSchema) (GeoJSONCollection, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", schema.url, nil)
	if err != nil {
		return GeoJSONCollection{}, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return GeoJSONCollection{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return GeoJSONCollection{}, fmt.Errorf("%s unexpected status code: %d", schema.name, resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return GeoJSONCollection{}, fmt.Errorf("read dataset %s: %w", schema.name, err)
	}

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return GeoJSONCollection{}, fmt.Errorf("decode raw dataset %s: %w", schema.name, err)
	}

	if err := validation.ValidateObject(ctx, c.logger, schema.name+".collection", raw, schema.collectionRequired, schema.collectionAllowed); err != nil {
		return GeoJSONCollection{}, err
	}

	featuresValue, ok := raw["features"]
	if !ok {
		return GeoJSONCollection{}, fmt.Errorf("%s dataset missing features array", schema.name)
	}

	featuresSlice, ok := featuresValue.([]any)
	if !ok {
		return GeoJSONCollection{}, fmt.Errorf("%s dataset features field has unexpected type %T", schema.name, featuresValue)
	}

	for idx, item := range featuresSlice {
		featureMap, ok := item.(map[string]any)
		if !ok {
			return GeoJSONCollection{}, fmt.Errorf("%s feature[%d] has unexpected type %T", schema.name, idx, item)
		}

		entityName := fmt.Sprintf("%s.features[%d]", schema.name, idx)
		if err := validation.ValidateObject(ctx, c.logger, entityName, featureMap, schema.featureRequired, schema.featureAllowed); err != nil {
			return GeoJSONCollection{}, err
		}

		propertiesValue, ok := featureMap["properties"]
		if !ok {
			return GeoJSONCollection{}, fmt.Errorf("%s missing properties", entityName)
		}

		propertiesMap, ok := propertiesValue.(map[string]any)
		if !ok {
			return GeoJSONCollection{}, fmt.Errorf("%s properties has unexpected type %T", entityName, propertiesValue)
		}

		if err := validation.ValidateObject(ctx, c.logger, entityName+".properties", propertiesMap, schema.propertiesRequired, schema.propertiesAllowed); err != nil {
			return GeoJSONCollection{}, err
		}
	}

	var collection GeoJSONCollection
	if err := json.Unmarshal(data, &collection); err != nil {
		return GeoJSONCollection{}, fmt.Errorf("decode dataset %s into struct: %w", schema.name, err)
	}

	return collection, nil
}
