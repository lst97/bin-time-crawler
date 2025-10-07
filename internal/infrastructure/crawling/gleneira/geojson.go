package gleneira

import (
	"errors"

	"bin-time-crawler/internal/domain/council"
)

// GeoJSONCollection represents the root of the Glen Eira GeoJSON dataset.
type GeoJSONCollection struct {
	Type     string           `json:"type"`
	BBox     []float64        `json:"bbox"`
	Features []GeoJSONFeature `json:"features"`
}

// GeoJSONFeature represents a single GeoJSON feature from the dataset.
type GeoJSONFeature struct {
	Type       string            `json:"type"`
	ID         string            `json:"id"`
	BBox       []float64         `json:"bbox"`
	Geometry   GeoJSONGeometry   `json:"geometry"`
	Properties GeoJSONProperties `json:"properties"`
}

// GeoJSONGeometry describes the geometric component of the feature.
type GeoJSONGeometry struct {
	Type        string          `json:"type"`
	Coordinates [][][][]float64 `json:"coordinates"`
}

// GeoJSONProperties captures service information for a polygon region.
type GeoJSONProperties struct {
	CallIfBinMissed      string `json:"Call if Bin Missed collection"`
	GreenWasteInfo       string `json:"Green Waste Info"`
	HardRubbishInfo      string `json:"Hard Rubbish Info"`
	HouseholdRubbishInfo string `json:"Household Rubbish Info"`
	RecyclingInfo        string `json:"Recycling Info"`
	GrnDates             string `json:"grn_dates"`
	GrnDay               string `json:"grn_day"`
	GrnStart             string `json:"grn_start"`
	GrnWeeks             int    `json:"grn_weeks"`
	RecDates             string `json:"rec_dates"`
	RecDay               string `json:"rec_day"`
	RecStart             string `json:"rec_start"`
	RecWeeks             int    `json:"rec_weeks"`
	RubDates             string `json:"rub_dates"`
	RubDay               string `json:"rub_day"`
	RubStart             string `json:"rub_start"`
	RubWeeks             int    `json:"rub_weeks"`
	OGRFiD               int    `json:"ogr_fid"`
}

// findFeatureForLocation scans the features for one containing the provided location point.
func findFeatureForLocation(features []GeoJSONFeature, location council.Location) (GeoJSONFeature, error) {
	for _, feature := range features {
		if feature.contains(location) {
			return feature, nil
		}
	}

	return GeoJSONFeature{}, errors.New("no feature found for location")
}

func (f GeoJSONFeature) contains(location council.Location) bool {
	lat := location.Latitude
	lon := location.Longitude

	if len(f.BBox) == 4 {
		minLon, minLat, maxLon, maxLat := f.BBox[0], f.BBox[1], f.BBox[2], f.BBox[3]
		if lon < minLon || lon > maxLon || lat < minLat || lat > maxLat {
			return false
		}
	}

	for _, polygon := range f.Geometry.Coordinates {
		if len(polygon) == 0 {
			continue
		}

		if pointInRing(polygon[0], lon, lat) {
			insideHole := false
			for _, hole := range polygon[1:] {
				if pointInRing(hole, lon, lat) {
					insideHole = true
					break
				}
			}

			if !insideHole {
				return true
			}
		}
	}

	return false
}

// pointInRing implements a ray-casting point-in-polygon test for a linear ring.
func pointInRing(ring [][]float64, lon, lat float64) bool {
	n := len(ring)
	if n < 3 {
		return false
	}

	inside := false
	j := n - 1
	for i := range n {
		xi, yi := coordPair(ring[i])
		xj, yj := coordPair(ring[j])

		if ((yi > lat) != (yj > lat)) && (yj != yi) {
			xIntersect := (xj-xi)*(lat-yi)/(yj-yi) + xi
			if lon < xIntersect {
				inside = !inside
			}
		}

		j = i
	}

	return inside
}

func coordPair(pair []float64) (lon, lat float64) {
	if len(pair) < 2 {
		return 0, 0
	}
	return pair[0], pair[1]
}
