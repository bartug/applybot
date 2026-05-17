package models

import (
	"encoding/json"
	"time"
)

// Profile = bir CV'ye bağlı arama tercihleri.
type Profile struct {
	ID                  int64           `json:"id"`
	CVID                *int64          `json:"cv_id,omitempty"`
	Name                string          `json:"name"`
	Category            string          `json:"category"`             // dev|analyst|product|project|data|design|other
	TargetRoles         []string        `json:"target_roles"`
	Locations           []string        `json:"locations"`
	Languages           []string        `json:"languages"`
	SalaryMin           *int            `json:"salary_min,omitempty"`
	SalaryMax           *int            `json:"salary_max,omitempty"`
	MustHaveSkills      []string        `json:"must_have_skills"`
	NiceToHave          []string        `json:"nice_to_have"`
	ImmigrationFriendly bool            `json:"immigration_friendly"`
	ContactEmail        string          `json:"contact_email,omitempty"`
	CoverLetterLang     string          `json:"cover_letter_lang"` // 'en','tr', ...
	Extra               json.RawMessage `json:"extra,omitempty"`
	IsActive            bool            `json:"is_active"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

// Valid categories
var ValidCategories = map[string]string{
	"dev":     "Software Developer / Engineer",
	"analyst": "Data / Business Analyst",
	"product": "Product Manager / Owner",
	"project": "Project Manager",
	"data":    "Data Scientist / ML Engineer",
	"design":  "UX / UI / Product Designer",
	"other":   "Diğer",
}
