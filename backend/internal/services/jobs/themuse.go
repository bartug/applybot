package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// TheMuse — public API, no auth required.
// Docs: https://www.themuse.com/developers/api/v2
type TheMuse struct {
	client *http.Client
}

func NewTheMuse() *TheMuse {
	return &TheMuse{client: &http.Client{Timeout: 20 * time.Second}}
}

func (m *TheMuse) Name() string { return "themuse" }

type museResp struct {
	Page     int  `json:"page"`
	PageCount int `json:"page_count"`
	Results  []struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Contents string `json:"contents"`
		Refs     struct {
			LandingPage string `json:"landing_page"`
		} `json:"refs"`
		Company struct {
			Name string `json:"name"`
			ID   int    `json:"id"`
		} `json:"company"`
		Locations []struct {
			Name string `json:"name"`
		} `json:"locations"`
		Levels []struct {
			Name string `json:"name"`
		} `json:"levels"`
		Categories []struct {
			Name string `json:"name"`
		} `json:"categories"`
		PublicationDate string `json:"publication_date"`
	} `json:"results"`
}

func (m *TheMuse) Fetch(ctx context.Context, q Query) ([]RawJob, error) {
	page := q.Page
	if page <= 0 {
		page = 1
	}

	u, _ := url.Parse("https://www.themuse.com/api/public/jobs")
	qs := u.Query()
	qs.Set("page", strconv.Itoa(page-1)) // 0-indexed in TheMuse
	qs.Set("descending", "true")
	// kategori — software engineering default
	qs.Set("category", "Software Engineer")
	// remote filter (best effort, kullanıcı remote istediyse)
	if q.RemoteOnly {
		qs.Set("flexibility", "Flexible / Remote")
	}
	u.RawQuery = qs.Encode()

	req, _ := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	req.Header.Set("User-Agent", "applybot/0.3")
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("themuse: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return nil, fmt.Errorf("themuse http %d: %s", resp.StatusCode, string(body))
	}

	var data museResp
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("themuse decode: %w", err)
	}

	out := make([]RawJob, 0, len(data.Results))
	for _, j := range data.Results {
		raw, _ := json.Marshal(j)
		var posted *time.Time
		if j.PublicationDate != "" {
			if t, err := time.Parse(time.RFC3339, j.PublicationDate); err == nil {
				posted = &t
			}
		}
		loc := ""
		remote := false
		if len(j.Locations) > 0 {
			loc = j.Locations[0].Name
			remote = strings.Contains(strings.ToLower(loc), "remote") ||
				strings.Contains(strings.ToLower(loc), "flexible")
		}
		out = append(out, RawJob{
			Source:      "themuse",
			ExternalID:  strconv.Itoa(j.ID),
			Title:       j.Name,
			Company:     j.Company.Name,
			Location:    loc,
			Remote:      remote,
			Description: stripHTML(j.Contents),
			URL:         j.Refs.LandingPage,
			Language:    "en",
			PostedAt:    posted,
			Raw:         raw,
		})
	}
	return out, nil
}
