package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Adzuna — REST API, requires APP_ID + APP_KEY.
// Docs: https://developer.adzuna.com/docs
// Free tier: ~250 req/day, 16 countries
type Adzuna struct {
	client    *http.Client
	appID     string
	appKey    string
	countries []string // tarama yapılacak ülkeler
}

func NewAdzuna(appID, appKey string) *Adzuna {
	return &Adzuna{
		client: &http.Client{Timeout: 25 * time.Second},
		appID:  appID,
		appKey: appKey,
		// Default: göç dostu / büyük Avrupa ülkeleri + US + UK
		countries: []string{"gb", "de", "nl", "fr", "us", "ca", "au", "at", "ch", "pl"},
	}
}

func (a *Adzuna) Name() string { return "adzuna" }

func (a *Adzuna) Configured() bool {
	return a.appID != "" && a.appKey != ""
}

func (a *Adzuna) SetCountries(c []string) { a.countries = c }

type adzunaResp struct {
	Count   int `json:"count"`
	Results []struct {
		ID           string  `json:"id"`
		Title        string  `json:"title"`
		Description  string  `json:"description"`
		RedirectURL  string  `json:"redirect_url"`
		Created      string  `json:"created"`
		SalaryMin    float64 `json:"salary_min"`
		SalaryMax    float64 `json:"salary_max"`
		SalaryIsPredicted string `json:"salary_is_predicted"`
		Company      struct {
			DisplayName string `json:"display_name"`
		} `json:"company"`
		Location struct {
			DisplayName string   `json:"display_name"`
			Area        []string `json:"area"`
		} `json:"location"`
		Category struct {
			Tag   string `json:"tag"`
			Label string `json:"label"`
		} `json:"category"`
		ContractType string `json:"contract_type"`
		ContractTime string `json:"contract_time"`
	} `json:"results"`
}

func (a *Adzuna) Fetch(ctx context.Context, q Query) ([]RawJob, error) {
	if !a.Configured() {
		return nil, errors.New("adzuna: ADZUNA_APP_ID veya ADZUNA_APP_KEY tanımlı değil")
	}

	what := strings.Join(q.Keywords, " ")
	if what == "" && len(q.Roles) > 0 {
		what = q.Roles[0]
	}

	page := q.Page
	if page <= 0 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize <= 0 || pageSize > 50 {
		pageSize = 20
	}

	var all []RawJob
	for _, country := range a.countries {
		jobs, err := a.fetchCountry(ctx, country, what, page, pageSize, q)
		if err != nil {
			// rate limit veya hata olursa diğer ülkelerle devam et
			continue
		}
		all = append(all, jobs...)
	}
	return all, nil
}

func (a *Adzuna) fetchCountry(ctx context.Context, country, what string, page, pageSize int, q Query) ([]RawJob, error) {
	u, _ := url.Parse(fmt.Sprintf("https://api.adzuna.com/v1/api/jobs/%s/search/%d", country, page))
	qs := u.Query()
	qs.Set("app_id", a.appID)
	qs.Set("app_key", a.appKey)
	qs.Set("results_per_page", strconv.Itoa(pageSize))
	qs.Set("content-type", "application/json")
	if what != "" {
		qs.Set("what", what)
	}
	if q.SalaryMin > 0 {
		qs.Set("salary_min", strconv.Itoa(q.SalaryMin))
	}
	if q.SalaryMax > 0 {
		qs.Set("salary_max", strconv.Itoa(q.SalaryMax))
	}
	u.RawQuery = qs.Encode()

	req, _ := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	req.Header.Set("User-Agent", "applybot/0.3")
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return nil, fmt.Errorf("adzuna %s http %d: %s", country, resp.StatusCode, string(body))
	}

	var data adzunaResp
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("adzuna decode: %w", err)
	}

	out := make([]RawJob, 0, len(data.Results))
	for _, j := range data.Results {
		raw, _ := json.Marshal(j)
		var posted *time.Time
		if j.Created != "" {
			if t, err := time.Parse(time.RFC3339, j.Created); err == nil {
				posted = &t
			}
		}

		// Salary blob
		var salaryBlob json.RawMessage
		if j.SalaryMin > 0 || j.SalaryMax > 0 {
			b, _ := json.Marshal(map[string]any{
				"min":          j.SalaryMin,
				"max":          j.SalaryMax,
				"is_predicted": j.SalaryIsPredicted == "1",
				"period":       "year",
			})
			salaryBlob = b
		}

		out = append(out, RawJob{
			Source:      "adzuna",
			ExternalID:  fmt.Sprintf("%s/%s", country, j.ID),
			Title:       j.Title,
			Company:     j.Company.DisplayName,
			Location:    j.Location.DisplayName,
			Remote: containsAnyFold(j.Title+" "+j.Description+" "+j.Location.DisplayName,
				[]string{"remote", "work from home", "telecommute"}),
			Description: stripHTML(j.Description),
			URL:         j.RedirectURL,
			Language:    countryLanguage(country),
			PostedAt:    posted,
			Salary:      salaryBlob,
			Raw:         raw,
		})
	}
	return out, nil
}

func containsAnyFold(haystack string, needles []string) bool {
	hay := strings.ToLower(haystack)
	for _, n := range needles {
		if strings.Contains(hay, strings.ToLower(n)) {
			return true
		}
	}
	return false
}

func countryLanguage(c string) string {
	switch strings.ToLower(c) {
	case "de", "at", "ch":
		return "de"
	case "fr":
		return "fr"
	case "nl":
		return "nl"
	case "pl":
		return "pl"
	case "es":
		return "es"
	case "it":
		return "it"
	case "br":
		return "pt"
	case "ru":
		return "ru"
	default:
		return "en"
	}
}
