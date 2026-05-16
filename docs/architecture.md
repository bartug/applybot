# Architecture

## Bileşenler

### Backend (Go)
- **API** (`cmd/api`) — HTTP REST endpoints, chi router
- **Worker** (`cmd/worker`) — Background processor, Redis queue tüketici (run.fetch, match.score, materials.generate)

### Frontend (Next.js 15)
- App Router, Server + Client component karması
- Tailwind 3 + shadcn-style component'lar
- `/api/*` rewrite ile backend'e proxy

### Data
- **PostgreSQL 16** — primary store: cv, profile, run, job, match, application
- **Redis 7** — job queue + cache (Claude rate limit için throttle)

### Dış Servisler
- **Claude API** — CV parse, match scoring, cover letter, CV uyarlama
- **Adzuna / JSearch / Remotive / WWR / EURES** — Job aggregation
- **SMTP** — Kullanıcının Gmail/SMTP'si, başvuru email'leri

## Akış (Detaylı)

### 1. CV Hazırlama
```
Yöntem A — Folder watcher:
  Kullanıcı   storage/cvs/myresume.pdf  →  
  Worker periyodik tarar →  yeni dosya bulursa parse kuyruğa atar

Yöntem B — UI upload:
  POST /api/v1/cv  (multipart PDF/DOCX)
  → backend save to storage/cvs/{filename}
  → enqueue cv.parse

cv.parse worker:
  → PDF/DOCX → text (pdf2text / docx2text Go lib)
  → Claude API: "Extract structured CV from this text → JSON schema {name, contact, summary, skills[], experience[], education[], languages[]}"
  → DB: insert/update cv row
```

### 2. Profil Formu
```
POST /api/v1/profile
{
  cv_id,
  target_roles: ["software-developer", "full-stack", "backend"],
  category: "dev",   // dev | analyst | product | project | data | design
  locations: ["remote", "europe", "germany", "netherlands"],
  languages: ["en", "tr"],
  salary_min: 60000,
  salary_max: 120000,
  must_have_skills: ["go", "java", "react"],
  nice_to_have: ["typescript", "kubernetes"],
  immigration_friendly: true   // Avrupa göçü için filter
}
```

### 3. Run Başlatma
```
POST /api/v1/runs
{ profile_id, sources: ["adzuna","remotive","wwr","jsearch"] }

→ Backend: yeni run row + enqueue "run.fetch"
→ Worker (run.fetch):
    for each enabled source in parallel:
      fetch jobs matching profile (paginate)
      for each job:
        insert into jobs table (raw + normalized)
        enqueue "match.score" for {job_id, cv_id, profile_id}
    update run status
```

### 4. Eşleştirme
```
Worker (match.score):
  → Read cv (parsed JSON) + job (raw + description)
  → Claude API:
      prompt: "Score this job match 0-100 against this CV. Output JSON:
       {score, reasoning, matched_skills[], missing_skills[], red_flags[]}"
  → DB: insert into matches
  → if score >= threshold (default 65):
      enqueue "materials.generate"
```

### 5. Materyal Üretimi
```
Worker (materials.generate):
  → Read cv + job + match
  → Claude API:
      "Generate cover letter for this job using this CV.
       Tone: professional, concise (200-300 words). Language: {job.language or en}.
       Highlight: {match.matched_skills}.
       Output: {cover_letter_md, suggested_cv_adjustments[]}"
  → Optional: also generate adapted CV (reorder skills, rewrite summary)
  → DB: insert into applications (status=draft)
```

### 6. Liste UI
```
GET /api/v1/runs/{id}?sort=score:desc&filter=remote:true
→ paginated list with: title, company, role, location, language, score, app_status

Sağ panel (job seçilince):
GET /api/v1/applications?match_id={id}
→ { cover_letter_md, adapted_cv_md, original_job_url, ... }
```

### 7. Gönderim
```
POST /api/v1/applications/{id}/send
  { editor_overrides?: {...} }   // kullanıcı editlemişse
  → SMTP send to job.contact_email (varsa) veya mailto: link
  → status=sent, sent_at=now

POST /api/v1/applications/send-all
  { match_ids: [...], min_score: 70 }
  → background: for each, send with rate limit (1/min default)
```

### 8. Rapor
```
GET /api/v1/applications?status=sent&from=...&to=...
  → filtreli liste
GET /api/v1/applications/export?format=csv
  → CSV download
```

## Veri Modeli

```sql
cv (
  id BIGSERIAL PK,
  user_id BIGINT,
  file_path TEXT NOT NULL,
  file_hash TEXT UNIQUE,         -- duplicate upload check
  parsed_json JSONB,             -- Claude'un çıkardığı structured CV
  created_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ
)

profile (
  id BIGSERIAL PK,
  cv_id BIGINT REFERENCES cv,
  category TEXT,                  -- dev/analyst/product/project/data/design
  target_roles TEXT[],
  locations TEXT[],
  languages TEXT[],
  salary_min INT,
  salary_max INT,
  must_have_skills TEXT[],
  nice_to_have TEXT[],
  immigration_friendly BOOL,
  extra JSONB,
  created_at TIMESTAMPTZ
)

run (
  id BIGSERIAL PK,
  profile_id BIGINT REFERENCES profile,
  sources TEXT[],
  status TEXT,                    -- pending/fetching/matching/done/failed
  jobs_fetched INT DEFAULT 0,
  jobs_matched INT DEFAULT 0,
  created_at TIMESTAMPTZ,
  completed_at TIMESTAMPTZ
)

job (
  id BIGSERIAL PK,
  run_id BIGINT REFERENCES run,
  source TEXT,                    -- 'adzuna', 'remotive', ...
  external_id TEXT,
  title TEXT,
  company TEXT,
  location TEXT,
  remote BOOL,
  salary JSONB,
  language TEXT,                  -- iş ilanının dili
  description TEXT,
  url TEXT,
  contact_email TEXT,             -- ATS'ten alınamıyorsa NULL
  posted_at TIMESTAMPTZ,
  raw JSONB,
  created_at TIMESTAMPTZ,
  UNIQUE(source, external_id)
)

match (
  id BIGSERIAL PK,
  job_id BIGINT REFERENCES job,
  cv_id BIGINT REFERENCES cv,
  score INT,                      -- 0-100
  reasoning TEXT,
  matched_skills TEXT[],
  missing_skills TEXT[],
  red_flags TEXT[],
  scored_at TIMESTAMPTZ
)

application (
  id BIGSERIAL PK,
  match_id BIGINT REFERENCES match,
  cover_letter_md TEXT,
  adapted_cv_md TEXT,
  cv_pdf_path TEXT,                -- generated PDF
  status TEXT,                     -- draft/approved/sent/failed/responded
  sent_at TIMESTAMPTZ,
  response_at TIMESTAMPTZ,
  response_summary TEXT,
  edited_by_user BOOL DEFAULT FALSE,
  created_at TIMESTAMPTZ
)
```

## Faz Roadmap

| Faz | Ne | Status |
|-----|----|--------|
| B1 | Scaffold + Docker compose + smoke health | ✅ |
| B2 | CV folder/upload + Claude parse + profile form | ⏳ |
| B3 | Job sources (Adzuna, Remotive, WWR, JSearch) | ⏳ |
| B4 | Matcher (Claude scoring) + match table | ⏳ |
| B5 | Generator (cover letter + CV adapt) | ⏳ |
| B6 | List UI + preview side panel + send/send-all + SMTP | ⏳ |
| B7 | Reporting + export + filters | ⏳ |
