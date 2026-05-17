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

// Remotive — public API, no auth needed.
// Docs: https://remotive.com/api-documentation
type Remotive struct {
	client *http.Client
}

func NewRemotive() *Remotive {
	return &Remotive{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (r *Remotive) Name() string { return "remotive" }

type remotiveResp struct {
	JobCount int `json:"job-count"`
	Jobs     []struct {
		ID             int    `json:"id"`
		URL            string `json:"url"`
		Title          string `json:"title"`
		CompanyName    string `json:"company_name"`
		Category       string `json:"category"`
		JobType        string `json:"job_type"`
		CandidateRequiredLocation string `json:"candidate_required_location"`
		Description    string `json:"description"`
		PublicationDate string `json:"publication_date"`
		Salary         string `json:"salary"`
		Tags           []string `json:"tags"`
	} `json:"jobs"`
}

func (r *Remotive) Fetch(ctx context.Context, q Query) ([]RawJob, error) {
	limit := q.PageSize
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	// Build search: birden fazla keyword varsa OR-style join "+" ile
	search := strings.Join(q.Keywords, " ")
	if search == "" && len(q.Roles) > 0 {
		search = q.Roles[0]
	}

	u, _ := url.Parse("https://remotive.com/api/remote-jobs")
	qs := u.Query()
	if search != "" {
		qs.Set("search", search)
	}
	qs.Set("limit", strconv.Itoa(limit))
	// category filter (programming için)
	qs.Set("category", "software-dev")
	u.RawQuery = qs.Encode()

	req, _ := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	req.Header.Set("User-Agent", "applybot/0.3 (+https://github.com/bartug/applybot)")
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("remotive: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return nil, fmt.Errorf("remotive http %d: %s", resp.StatusCode, string(body))
	}

	var data remotiveResp
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("remotive decode: %w", err)
	}

	out := make([]RawJob, 0, len(data.Jobs))
	for _, j := range data.Jobs {
		raw, _ := json.Marshal(j)
		var posted *time.Time
		if j.PublicationDate != "" {
			if t, err := time.Parse(time.RFC3339, j.PublicationDate); err == nil {
				posted = &t
			}
		}
		out = append(out, RawJob{
			Source:      "remotive",
			ExternalID:  strconv.Itoa(j.ID),
			Title:       j.Title,
			Company:     j.CompanyName,
			Location:    j.CandidateRequiredLocation,
			Remote:      true, // remotive = remote-only
			Description: stripHTML(j.Description),
			URL:         j.URL,
			Language:    "en",
			PostedAt:    posted,
			Raw:         raw,
		})
	}
	return out, nil
}

// stripHTML — very basic HTML to text (drops tags, keeps content).
// Yeterince iyi description preview için.
func stripHTML(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			b.WriteRune(r)
		}
	}
	// HTML entity'leri en yaygın olanları temizle
	out := b.String()
	out = strings.ReplaceAll(out, "&nbsp;", " ")
	out = strings.ReplaceAll(out, "&amp;", "&")
	out = strings.ReplaceAll(out, "&lt;", "<")
	out = strings.ReplaceAll(out, "&gt;", ">")
	out = strings.ReplaceAll(out, "&#39;", "'")
	out = strings.ReplaceAll(out, "&quot;", `"`)
	// Multiple whitespace → single space, ama paragraf yapısını koru
	return strings.TrimSpace(out)
}
