package council

// Location represents a geographic point using WGS84 coordinates.
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Valid reports whether the location has been initialised with non-zero bounds.
func (l Location) Valid() bool {
	return l.Latitude != 0 && l.Longitude != 0
}
