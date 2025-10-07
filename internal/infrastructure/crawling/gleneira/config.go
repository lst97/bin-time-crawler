package gleneira

import "bin-time-crawler/internal/infrastructure/crawling/registry"

var (
	gleneiraResources      = registry.MustCouncil("glen-eira")
	residentialDatasetURL  = gleneiraResources.Dataset.Residential
	commercialDatasetURL   = gleneiraResources.Dataset.Commercial
	combinedDatasetSources = registry.JoinDatasetSources(gleneiraResources.Dataset)
)

// datasetSchema defines validation requirements for a remote dataset.
type datasetSchema struct {
	name               string
	url                string
	collectionRequired []string
	collectionAllowed  []string
	featureRequired    []string
	featureAllowed     []string
	propertiesRequired []string
	propertiesAllowed  []string
}

// DatasetConfig bundles schema metadata with region builders to support modular datasets.
type DatasetConfig struct {
	Key           string
	Schema        datasetSchema
	BuildRegion   func(GeoJSONFeature) map[string]any
	IncludeLinks  bool
	IncludeContact bool
}

var (
	residentialConfig = DatasetConfig{
		Key: "residential",
		Schema: datasetSchema{
			name:               "glen_eira.residential",
			url:                residentialDatasetURL,
			collectionRequired: []string{"type", "features"},
			collectionAllowed:  []string{"type", "features", "bbox"},
			featureRequired:    []string{"type", "geometry", "properties"},
			featureAllowed:     []string{"type", "id", "bbox", "geometry", "properties"},
			propertiesRequired: []string{
				"Call if Bin Missed collection",
				"Green Waste Info",
				"Hard Rubbish Info",
				"Household Rubbish Info",
				"Recycling Info",
				"grn_day",
				"grn_start",
				"grn_weeks",
				"rec_day",
				"rec_start",
				"rec_weeks",
				"rub_day",
				"rub_start",
				"rub_weeks",
			},
			propertiesAllowed: []string{
				"Call if Bin Missed collection",
				"Green Waste Info",
				"Hard Rubbish Info",
				"Household Rubbish Info",
				"Recycling Info",
				"grn_day",
				"grn_start",
				"grn_weeks",
				"rec_day",
				"rec_start",
				"rec_weeks",
				"rub_day",
				"rub_start",
				"rub_weeks",
				"grn_dates",
				"rec_dates",
				"rub_dates",
				"ogr_fid",
			},
		},
		BuildRegion:    buildResidentialRegionPayload,
		IncludeLinks:  true,
		IncludeContact: true,
	}

	commercialConfig = DatasetConfig{
		Key: "commercial",
		Schema: datasetSchema{
			name:               "glen_eira.commercial",
			url:                commercialDatasetURL,
			collectionRequired: []string{"type", "features"},
			collectionAllowed:  []string{"type", "features", "bbox"},
			featureRequired:    []string{"type", "geometry", "properties"},
			featureAllowed:     []string{"type", "id", "bbox", "geometry", "properties"},
			propertiesRequired: []string{
				"Call if Bin Missed collection",
				"Hard Rubbish Info",
				"Household Rubbish Info",
				"Recycling Info",
				"rec_day",
				"rec_start",
				"rec_weeks",
				"rub_day",
				"rub_start",
				"rub_weeks",
			},
			propertiesAllowed: []string{
				"Call if Bin Missed collection",
				"Hard Rubbish Info",
				"Household Rubbish Info",
				"Recycling Info",
				"rec_day",
				"rec_start",
				"rec_weeks",
				"rub_day",
				"rub_start",
				"rub_weeks",
				"rec_dates",
				"rub_dates",
				"ogr_fid",
			},
		},
		BuildRegion:    buildCommercialRegionPayload,
		IncludeLinks:  true,
		IncludeContact: true,
	}
)

var datasetConfigs = []DatasetConfig{residentialConfig, commercialConfig}
