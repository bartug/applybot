-- 002_runs: run, job, match tabloları

CREATE TABLE IF NOT EXISTS run (
    id              BIGSERIAL PRIMARY KEY,
    profile_id      BIGINT NOT NULL REFERENCES profile(id) ON DELETE CASCADE,
    sources         TEXT[] NOT NULL DEFAULT '{}',
    status          TEXT NOT NULL DEFAULT 'pending',   -- pending|fetching|matching|done|failed
    jobs_fetched    INT NOT NULL DEFAULT 0,
    jobs_matched    INT NOT NULL DEFAULT 0,
    error_message   TEXT,
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_run_profile ON run(profile_id);
CREATE INDEX IF NOT EXISTS idx_run_status ON run(status);
DROP TRIGGER IF EXISTS trg_run_updated_at ON run;
CREATE TRIGGER trg_run_updated_at BEFORE UPDATE ON run FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE IF NOT EXISTS job (
    id              BIGSERIAL PRIMARY KEY,
    run_id          BIGINT NOT NULL REFERENCES run(id) ON DELETE CASCADE,
    source          TEXT NOT NULL,           -- 'adzuna' | 'remotive' | 'wwr' | 'themuse' | 'jsearch'
    external_id     TEXT NOT NULL,
    title           TEXT NOT NULL,
    company         TEXT,
    location        TEXT,
    remote          BOOLEAN NOT NULL DEFAULT FALSE,
    salary          JSONB,                   -- {min,max,currency,period}
    language        TEXT,                    -- iş ilanı dili (en, tr, de...)
    description     TEXT,
    url             TEXT,
    contact_email   TEXT,                    -- ATS'ten geliyorsa
    posted_at       TIMESTAMPTZ,
    raw             JSONB,                   -- kaynaktan gelen ham veri
    keywords        TEXT[] DEFAULT '{}',     -- extract edilen anahtar kelimeler (skill tahmini için)
    pre_score       INT,                     -- 0-100 keyword-based pre-filter score
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(run_id, source, external_id)
);
CREATE INDEX IF NOT EXISTS idx_job_run ON job(run_id);
CREATE INDEX IF NOT EXISTS idx_job_pre_score ON job(pre_score DESC NULLS LAST);
CREATE INDEX IF NOT EXISTS idx_job_remote ON job(remote);

CREATE TABLE IF NOT EXISTS match (
    id              BIGSERIAL PRIMARY KEY,
    job_id          BIGINT NOT NULL REFERENCES job(id) ON DELETE CASCADE,
    cv_id           BIGINT NOT NULL REFERENCES cv(id) ON DELETE CASCADE,
    score           INT NOT NULL,               -- 0-100, Claude'un verdiği
    reasoning       TEXT,
    matched_skills  TEXT[] DEFAULT '{}',
    missing_skills  TEXT[] DEFAULT '{}',
    red_flags       TEXT[] DEFAULT '{}',
    scored_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(job_id, cv_id)
);
CREATE INDEX IF NOT EXISTS idx_match_score ON match(score DESC);
CREATE INDEX IF NOT EXISTS idx_match_job ON match(job_id);
