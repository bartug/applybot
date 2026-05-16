# Job Sources

Yasal/güvenli kaynaklar — LinkedIn/Indeed scraping yok.

## Adzuna

- **URL:** https://developer.adzuna.com
- **Auth:** APP_ID + APP_KEY (free tier)
- **Coverage:** 16 ülke (US, UK, DE, FR, NL, IT, ES, PL, AT, BE, CH, IN, AU, BR, CA, ZA, RU)
- **Rate limit:** ~250 req/day free tier
- **Endpoint:** `GET https://api.adzuna.com/v1/api/jobs/{country}/search/{page}`
- **Filters:** `what`, `where`, `salary_min`, `salary_max`, `category`, `distance`

## JSearch (RapidAPI)

- **URL:** https://rapidapi.com/letscrape-6bRBa3QguO5/api/jsearch
- **Auth:** X-RapidAPI-Key
- **Coverage:** Aggregator (LinkedIn, Indeed, Glassdoor, ZipRecruiter, vb.)
- **Rate limit:** Free tier 200 req/ay
- **Endpoint:** `GET /search?query=...&page=1`

## Remotive

- **URL:** https://remotive.com/api
- **Auth:** Yok
- **Coverage:** Remote-only
- **Endpoint:** `GET https://remotive.com/api/remote-jobs?search=...&limit=...`

## We Work Remotely

- **URL:** https://weworkremotely.com
- **Auth:** Yok
- **Coverage:** Remote
- **Format:** RSS feeds per category
  - `https://weworkremotely.com/categories/remote-programming-jobs.rss`
  - `https://weworkremotely.com/categories/remote-back-end-programming-jobs.rss`
  - `https://weworkremotely.com/categories/remote-front-end-programming-jobs.rss`
  - `https://weworkremotely.com/categories/remote-full-stack-programming-jobs.rss`

## The Muse

- **URL:** https://www.themuse.com/developers/api/v2
- **Auth:** Opsiyonel API key (rate limit artar)
- **Endpoint:** `GET https://www.themuse.com/api/public/jobs?category=...&level=...&page=...`

## EURES (EU)

- **URL:** https://eures.europa.eu
- **Auth:** Yok (data feeds)
- **Coverage:** AB üyesi ülkeler — göç/visa-friendly özellikler
- **Format:** API resmî değil, web ile scrape edilmesi gerekebilir → bu yüzden faz 2

## Implementation Pattern

Her source `internal/services/jobs/{source}.go` altında:

```go
type Source interface {
    Name() string
    Fetch(ctx context.Context, query Query) ([]Job, error)
}
```

Worker `run.fetch` job'unda paralel olarak tüm enable edilmiş source'ları çağırır, sonuçları normalize edip DB'ye yazar.
