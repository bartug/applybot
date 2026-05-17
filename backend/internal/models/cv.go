package models

import (
	"encoding/json"
	"time"
)

// ParsedCV is the structured CV produced by Claude from a raw resume file.
type ParsedCV struct {
	Name        string         `json:"name"`
	Email       string         `json:"email,omitempty"`
	Phone       string         `json:"phone,omitempty"`
	Location    string         `json:"location,omitempty"`
	Summary     string         `json:"summary,omitempty"`
	Skills      []string       `json:"skills"`
	Experience  []Experience   `json:"experience"`
	Education   []Education    `json:"education"`
	Languages   []Language     `json:"languages"`
	Links       []Link         `json:"links,omitempty"`
	Raw         map[string]any `json:"raw,omitempty"`
}

type Experience struct {
	Company     string    `json:"company"`
	Role        string    `json:"role"`
	StartDate   string    `json:"start_date,omitempty"` // YYYY-MM
	EndDate     string    `json:"end_date,omitempty"`   // YYYY-MM or "present"
	Location    string    `json:"location,omitempty"`
	Description string    `json:"description,omitempty"`
	Highlights  []string  `json:"highlights,omitempty"`
}

type Education struct {
	School     string `json:"school"`
	Degree     string `json:"degree,omitempty"`
	Field      string `json:"field,omitempty"`
	StartDate  string `json:"start_date,omitempty"`
	EndDate    string `json:"end_date,omitempty"`
}

type Language struct {
	Name  string `json:"name"`
	Level string `json:"level,omitempty"` // e.g. "C1", "Native", "Fluent"
}

type Link struct {
	Type string `json:"type"` // github, linkedin, website
	URL  string `json:"url"`
}

// CV is the persisted record.
type CV struct {
	ID          int64           `json:"id"`
	FileName    string          `json:"file_name"`
	FilePath    string          `json:"file_path"`
	FileHash    string          `json:"file_hash"`
	FileSize    int64           `json:"file_size"`
	MimeType    string          `json:"mime_type,omitempty"`
	ParsedJSON  json.RawMessage `json:"parsed_json,omitempty"`
	ParseStatus string          `json:"parse_status"` // pending | done | failed
	ParseError  string          `json:"parse_error,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}
