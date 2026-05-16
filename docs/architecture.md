# Architecture

## Bileşenler

### Backend (Go)
- **API** (`cmd/api`) — HTTP REST endpoints, chi router
- **Worker** (`cmd/worker`) — Background processor, Redis queue tüketici

### Frontend (Next.js 15)
- App Router, Server + Client components karması
- Tailwind 3 + shadcn-style component'lar
- `/api/*` rewrite ile backend'e proxy

### Data
- **PostgreSQL 16** — primary store: CV, run, job, application
- **Redis 7** — job queue + cache

### Dış Servisler
- **Claude API** — CV parse, match scoring, cover letter, CV uyarlama
- **Adzuna / JSearch / Remotive / WWR / EURES** — Job aggregation
- **SMTP** — Kullanıcının Gmail/SMTP'si, başvuru email'leri

## Akış (User Journey)

```
1. CV Upload
   POST /api/v1/cv  (multipart PDF)
   → backend: save to ./storage/cv/{user_id}/{hash}.pdf
   → enqueue Redis: "cv.parse" job
   → worker: Claude API ile parse → structured JSON
   → DB: insert cv row
   → response: { cv_id, status }

2. Profile + Preferences
   POST /api/v1/profile
   { role, locations, salary_range, skills, keywords, languages, ... }
   → DB: insert profile

3. Run Başlat
   POST /api/v1/runs
   { profile_id, sources: ["adzuna","remotive",...] }
   → enqueue: "run.fetch" job
   → worker: paralel job source çağrıları
   → her ilan için "match.score" enqueue
   → worker: Claude match scoring
   → DB: insert jobs + matches
   → SSE/polling ile UI'a progress

4. Materyal Üret
   POST /api/v1/applications
   { match_id }
   → enqueue: "materials.generate"
   → worker: Claude → cover letter + CV uyarlama
   → DB: application row (status: draft)

5. Onay + Gönderim
   POST /api/v1/applications/{id}/send
   { editor_overrides?: {...} }
   → backend: SMTP ile email gönder
   → DB: status = sent

6. Rapor
   GET /api/v1/applications?status=sent&from=...
   → list with filters
```

## Veri Modeli (Taslak)

```
cv
  id, user_id, file_path, parsed_json (jsonb), created_at

profile
  id, user_id, role, locations[], salary_min, salary_max,
  skills[], keywords[], languages[], extra_q jsonb, created_at

run
  id, profile_id, sources[], status, created_at, completed_at

job
  id, run_id, source, external_id, title, company, location,
  remote bool, salary jsonb, description, url, posted_at,
  raw jsonb, created_at

match
  id, job_id, cv_id, score (0-100), reasoning text,
  scored_at

application
  id, match_id, cover_letter text, cv_pdf_path,
  status (draft|approved|sent|failed),
  sent_at, response_at, response_summary text
```

## Faz Roadmap

| Faz | Ne | Status |
|-----|----|--------|
| B1 | Scaffold + Docker compose + smoke health | ✅ |
| B2 | CV upload + Claude parse | ⏳ |
| B3 | Job sources (Adzuna, Remotive, WWR) | ⏳ |
| B4 | Matcher (Claude scoring) | ⏳ |
| B5 | Generator (cover letter + CV PDF) | ⏳ |
| B6 | Approval UI + SMTP sender | ⏳ |
| B7 | Reporting + export + filters | ⏳ |
