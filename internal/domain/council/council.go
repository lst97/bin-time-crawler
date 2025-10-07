package council

import "time"

// ID uniquely identifies a council within the system.
type ID string

// Council represents a local government authority in Australia.
type Council struct {
	ID      ID
	Name    string
	State   string
	Website string
}

// CrawlResult captures structured data extracted during a crawl.
type CrawlResult struct {
	CouncilID     ID                 `json:"councilId"`
	Source        string             `json:"source"`
	RetrievedAt   time.Time          `json:"retrievedAt"`
	QueryLocation *Location          `json:"queryLocation,omitempty"`
	Payload       map[string]any     `json:"payload"`
}
