package jobs

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// WeWorkRemotely — public RSS feeds, no auth.
// Feed dizini: https://weworkremotely.com/categories
type WeWorkRemotely struct {
	client *http.Client
	// Birden fazla feed varsa hepsini topla.
	feeds []string
}

func NewWeWorkRemotely() *WeWorkRemotely {
	return &WeWorkRemotely{
		client: &http.Client{Timeout: 20 * time.Second},
		feeds: []string{
			"https://weworkremotely.com/categories/remote-programming-jobs.rss",
			"https://weworkremotely.com/categories/remote-back-end-programming-jobs.rss",
			"https://weworkremotely.com/categories/remote-front-end-programming-jobs.rss",
			"https://weworkremotely.com/categories/remote-full-stack-programming-jobs.rss",
			"https://weworkremotely.com/categories/remote-devops-sysadmin-jobs.rss",
			"https://weworkremotely.com/categories/remote-product-jobs.rss",
		},
	}
}

func (w *WeWorkRemotely) Name() string { return "wwr" }

type wwrFeed struct {
	XMLName xml.Name `xml:"rss"`
	Channel struct {
		Items []struct {
			GUID        string `xml:"guid"`
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			Description string `xml:"description"`
			PubDate     string `xml:"pubDate"`
			Region      string `xml:"region"`
		} `xml:"item"`
	} `xml:"channel"`
}

func (w *WeWorkRemotely) Fetch(ctx context.Context, q Query) ([]RawJob, error) {
	var combined []RawJob
	for _, url := range w.feeds {
		items, err := w.fetchOne(ctx, url)
		if err != nil {
			// Bir feed başarısız olursa diğerleriyle devam et
			continue
		}
		combined = append(combined, items...)
	}

	// Keyword filtreleme (RSS query parametresi desteklemediği için manual)
	if len(q.Keywords) > 0 {
		filtered := make([]RawJob, 0, len(combined))
		kws := lowerAll(q.Keywords)
		for _, j := range combined {
			hay := strings.ToLower(j.Title + " " + j.Description + " " + j.Company)
			matched := false
			for _, kw := range kws {
				if strings.Contains(hay, kw) {
					matched = true
					break
				}
			}
			if matched {
				filtered = append(filtered, j)
			}
		}
		combined = filtered
	}

	return combined, nil
}

func (w *WeWorkRemotely) fetchOne(ctx context.Context, url string) ([]RawJob, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "applybot/0.3 (+https://github.com/bartug/applybot)")
	resp, err := w.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("wwr %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, fmt.Errorf("wwr %s: status %d", url, resp.StatusCode)
	}

	var feed wwrFeed
	if err := xml.NewDecoder(resp.Body).Decode(&feed); err != nil {
		return nil, fmt.Errorf("wwr %s decode: %w", url, err)
	}

	out := make([]RawJob, 0, len(feed.Channel.Items))
	for _, item := range feed.Channel.Items {
		var posted *time.Time
		if item.PubDate != "" {
			if t, err := time.Parse(time.RFC1123Z, item.PubDate); err == nil {
				posted = &t
			} else if t, err := time.Parse(time.RFC1123, item.PubDate); err == nil {
				posted = &t
			}
		}

		// WWR title format: "Company: Job Title"
		company := ""
		title := item.Title
		if i := strings.Index(item.Title, ":"); i > 0 && i < 50 {
			company = strings.TrimSpace(item.Title[:i])
			title = strings.TrimSpace(item.Title[i+1:])
		}

		out = append(out, RawJob{
			Source:      "wwr",
			ExternalID:  item.GUID,
			Title:       title,
			Company:     company,
			Location:    item.Region,
			Remote:      true,
			Description: stripHTML(item.Description),
			URL:         item.Link,
			Language:    "en",
			PostedAt:    posted,
		})
	}
	return out, nil
}

func lowerAll(in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = strings.ToLower(s)
	}
	return out
}
