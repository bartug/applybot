package models

import (
	"encoding/json"
	"time"
)

// Run = bir profil için job source taraması.
type Run struct {
	ID           int64      `json:"id"`
	ProfileID    int64      `json:"profile_id"`
	Sources      []string   `json:"sources"`
	Status       string     `json:"status"` // pending|fetching|matching|done|failed
	JobsFetched  int        `json:"jobs_fetched"`
	JobsMatched  int        `json:"jobs_matched"`
	ErrorMessage string     `json:"error_message,omitempty"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

const (
	RunStatusPending  = "pending"
	RunStatusFetching = "fetching"
	RunStatusMatching = "matching"
	RunStatusDone     = "done"
	RunStatusFailed   = "failed"
)

// Job = job source'tan toplanan tek bir ilan.
type Job struct {
	ID            int64           `json:"id"`
	RunID         int64           `json:"run_id"`
	Source        string          `json:"source"`
	ExternalID    string          `json:"external_id"`
	Title         string          `json:"title"`
	Company       string          `json:"company,omitempty"`
	Location      string          `json:"location,omitempty"`
	Remote        bool            `json:"remote"`
	Salary        json.RawMessage `json:"salary,omitempty"`
	Language      string          `json:"language,omitempty"`
	Description   string          `json:"description,omitempty"`
	URL           string          `json:"url,omitempty"`
	ContactEmail  string          `json:"contact_email,omitempty"`
	PostedAt      *time.Time      `json:"posted_at,omitempty"`
	Raw           json.RawMessage `json:"raw,omitempty"`
	Keywords      []string        `json:"keywords,omitempty"`
	PreScore      *int            `json:"pre_score,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
}

// Match = bir job için bir CV'nin skoru (Claude tarafından üretilir).
type Match struct {
	ID             int64     `json:"id"`
	JobID          int64     `json:"job_id"`
	CVID           int64     `json:"cv_id"`
	Score          int       `json:"score"` // 0-100
	Reasoning      string    `json:"reasoning,omitempty"`
	MatchedSkills  []string  `json:"matched_skills,omitempty"`
	MissingSkills  []string  `json:"missing_skills,omitempty"`
	RedFlags       []string  `json:"red_flags,omitempty"`
	ScoredAt       time.Time `json:"scored_at"`
}

// JobWithMatch = list view için job + onun match'i birlikte.
type JobWithMatch struct {
	Job
	Match *Match `json:"match,omitempty"`
}
