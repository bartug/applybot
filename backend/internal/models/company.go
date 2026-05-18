package models

import (
	"encoding/json"
	"time"
)

// DiscoveryRun = bir profil için şirket keşfi çalışması.
type DiscoveryRun struct {
	ID             int64      `json:"id"`
	ProfileID      int64      `json:"profile_id"`
	Countries      []string   `json:"countries"`
	Sectors        []string   `json:"sectors"`
	TargetCount    int        `json:"target_count"`
	CompaniesFound int        `json:"companies_found"`
	Status         string     `json:"status"` // pending|running|done|failed
	ErrorMessage   string     `json:"error_message,omitempty"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

const (
	DiscoveryStatusPending = "pending"
	DiscoveryStatusRunning = "running"
	DiscoveryStatusDone    = "done"
	DiscoveryStatusFailed  = "failed"
)

// Company = Claude tarafından keşfedilen veya kullanıcı eklediği şirket.
type Company struct {
	ID              int64           `json:"id"`
	ProfileID       int64           `json:"profile_id"`
	DiscoveryRunID  *int64          `json:"discovery_run_id,omitempty"`
	Name            string          `json:"name"`
	Domain          string          `json:"domain,omitempty"`
	Website         string          `json:"website,omitempty"`
	Country         string          `json:"country,omitempty"`
	City            string          `json:"city,omitempty"`
	Sector          string          `json:"sector,omitempty"`
	Description     string          `json:"description,omitempty"`
	SizeEstimate    string          `json:"size_estimate,omitempty"`
	RelevanceScore  *int            `json:"relevance_score,omitempty"`
	ContactEmail    string          `json:"contact_email,omitempty"`
	LinkedinURL     string          `json:"linkedin_url,omitempty"`
	CareersURL      string          `json:"careers_url,omitempty"`
	Status          string          `json:"status"` // discovered|approved|contacted|rejected
	Notes           string          `json:"notes,omitempty"`
	Raw             json.RawMessage `json:"raw,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

const (
	CompanyStatusDiscovered = "discovered"
	CompanyStatusApproved   = "approved"
	CompanyStatusContacted  = "contacted"
	CompanyStatusRejected   = "rejected"
)

// Outreach = bir şirkete gönderilen / gönderilecek cold başvuru.
type Outreach struct {
	ID              int64      `json:"id"`
	CompanyID       int64      `json:"company_id"`
	CVID            *int64     `json:"cv_id,omitempty"`
	ProfileID       int64      `json:"profile_id"`
	Subject         string     `json:"subject,omitempty"`
	CoverLetter     string     `json:"cover_letter,omitempty"`
	CoverLetterLang string     `json:"cover_letter_lang"`
	Status          string     `json:"status"` // draft|approved|sent|failed|responded
	SentAt          *time.Time `json:"sent_at,omitempty"`
	SentToEmail     string     `json:"sent_to_email,omitempty"`
	ResponseAt      *time.Time `json:"response_at,omitempty"`
	ResponseSummary string     `json:"response_summary,omitempty"`
	EditedByUser    bool       `json:"edited_by_user"`
	ErrorMessage    string     `json:"error_message,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

const (
	OutreachStatusDraft     = "draft"
	OutreachStatusApproved  = "approved"
	OutreachStatusSent      = "sent"
	OutreachStatusFailed    = "failed"
	OutreachStatusResponded = "responded"
)

// ValidSectors — UI dropdown için label haritası.
var ValidSectors = map[string]string{
	"software":   "Software / SaaS",
	"fintech":    "Fintech",
	"finance":    "Finance / Banking",
	"ai":         "AI / ML",
	"data":       "Data / Analytics",
	"healthtech": "Healthtech",
	"edtech":     "Edtech",
	"climate":    "Climate / Sustainability",
	"cyber":      "Cybersecurity",
	"ecom":       "E-commerce / Retail",
	"gaming":     "Gaming",
	"crypto":     "Crypto / Blockchain",
	"consulting": "IT Consulting",
	"telecom":    "Telecom",
}

// ValidCountries — common Europe + worldwide. UI dropdown için kısa kod.
var ValidCountries = map[string]string{
	"dk": "Denmark",
	"se": "Sweden",
	"no": "Norway",
	"fi": "Finland",
	"is": "Iceland",
	"de": "Germany",
	"nl": "Netherlands",
	"be": "Belgium",
	"at": "Austria",
	"ch": "Switzerland",
	"fr": "France",
	"lu": "Luxembourg",
	"ie": "Ireland",
	"gb": "United Kingdom",
	"es": "Spain",
	"pt": "Portugal",
	"it": "Italy",
	"pl": "Poland",
	"cz": "Czech Republic",
	"ee": "Estonia",
	"lt": "Lithuania",
	"lv": "Latvia",
	"us": "United States",
	"ca": "Canada",
	"au": "Australia",
	"sg": "Singapore",
	"ae": "UAE",
}
