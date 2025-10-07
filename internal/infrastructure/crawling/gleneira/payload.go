package gleneira

import "strings"

func buildResidentialRegionPayload(feature GeoJSONFeature) map[string]any {
	region := map[string]any{
		"id":   feature.ID,
		"bbox": feature.BBox,
	}

	services := map[string]any{
		"rubbish":   buildService(feature.Properties.RubDay, feature.Properties.RubStart, feature.Properties.RubWeeks, feature.Properties.RubDates),
		"recycling": buildService(feature.Properties.RecDay, feature.Properties.RecStart, feature.Properties.RecWeeks, feature.Properties.RecDates),
	}

	if feature.Properties.GrnDay != "" {
		services["greenWaste"] = buildService(feature.Properties.GrnDay, feature.Properties.GrnStart, feature.Properties.GrnWeeks, feature.Properties.GrnDates)
	}

	return map[string]any{
		"region":   region,
		"services": services,
	}
}

func buildCommercialRegionPayload(feature GeoJSONFeature) map[string]any {
	region := map[string]any{
		"id":   feature.ID,
		"bbox": feature.BBox,
	}

	services := map[string]any{
		"rubbish":   buildService(feature.Properties.RubDay, feature.Properties.RubStart, feature.Properties.RubWeeks, feature.Properties.RubDates),
		"recycling": buildService(feature.Properties.RecDay, feature.Properties.RecStart, feature.Properties.RecWeeks, feature.Properties.RecDates),
	}

	return map[string]any{
		"region":   region,
		"services": services,
	}
}

func buildService(day, start string, frequency int, extraDates string) map[string]any {
	service := map[string]any{
		"day":       day,
		"startDate": start,
		"frequency": frequency,
	}

	if trimmed := strings.TrimSpace(extraDates); trimmed != "" {
		service["extraDates"] = trimmed
	}

	return service
}

func buildContactInfo(feature GeoJSONFeature) map[string]any {
	phone := strings.TrimSpace(feature.Properties.CallIfBinMissed)
	if phone == "" {
		return nil
	}

	return map[string]any{"phone": phone}
}

func buildLinksInfo(feature GeoJSONFeature) map[string]string {
	links := map[string]string{}

	if value := strings.TrimSpace(feature.Properties.HouseholdRubbishInfo); value != "" {
		links["household"] = value
	}
	if value := strings.TrimSpace(feature.Properties.RecyclingInfo); value != "" {
		links["recycling"] = value
	}
	if value := strings.TrimSpace(feature.Properties.GreenWasteInfo); value != "" {
		links["green"] = value
	}
	if value := strings.TrimSpace(feature.Properties.HardRubbishInfo); value != "" {
		links["hard"] = value
	}

	return links
}

