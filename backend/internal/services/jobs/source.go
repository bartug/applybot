// Package jobs — public job-source clients (no LinkedIn/Indeed scraping).
package jobs

import (
	"context"
	"encoding/json"
	"time"
)

// Query is the input to a Source.Fetch call.
type Query struct {
	Keywords     []string // OR'd search keywords (e.g. ["golang", "java"])
	Roles        []string // target role titles (e.g. "Full Stack Developer")
	Locations    []string // remote, country/city codes
	Languages    []string // job listing languages (best-effort)
	SalaryMin    int
	SalaryMax    int
	RemoteOnly   bool
	Page         int // 1-indexed
	PageSize     int // 0 → source's default
}

// RawJob is the normalized job representation returned by all sources.
type RawJob struct {
	Source       string          // identifier of the source (e.g. "remotive")
	ExternalID   string          // source-side stable id (used for dedup)
	Title        string
	Company      string
	Location     string
	Remote       bool
	Description  string
	URL          string
	Language     string          // best-effort detection
	PostedAt     *time.Time
	Salary       json.RawMessage // jsonb-friendly {min,max,currency,period}
	ContactEmail string          // ATS yoksa boş
	Raw          json.RawMessage // ham veri
}

// Source is the interface every job board client must implement.
type Source interface {
	Name() string
	// Fetch returns up to PageSize jobs matching the query.
	// Sources that don't support paging should ignore Page (return first page).
	// Returning ([], nil) is legal when no results.
	Fetch(ctx context.Context, q Query) ([]RawJob, error)
}

// SourceRegistry — name → factory.
type SourceRegistry struct {
	sources map[string]Source
}

func NewSourceRegistry() *SourceRegistry {
	return &SourceRegistry{sources: make(map[string]Source)}
}

func (r *SourceRegistry) Register(s Source) {
	r.sources[s.Name()] = s
}

func (r *SourceRegistry) Get(name string) (Source, bool) {
	s, ok := r.sources[name]
	return s, ok
}

func (r *SourceRegistry) Names() []string {
	out := make([]string, 0, len(r.sources))
	for n := range r.sources {
		out = append(out, n)
	}
	return out
}
