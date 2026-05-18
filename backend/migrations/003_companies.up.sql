-- 003_companies: discovery_run + company + outreach
-- Cold outreach feature: ilan olmasa da şirketlere doğrudan başvuru.

CREATE TABLE IF NOT EXISTS discovery_run (
    id              BIGSERIAL PRIMARY KEY,
    profile_id      BIGINT NOT NULL REFERENCES profile(id) ON DELETE CASCADE,
    countries       TEXT[] NOT NULL,
    sectors         TEXT[] NOT NULL,
    target_count    INT NOT NULL DEFAULT 50,
    companies_found INT NOT NULL DEFAULT 0,
    status          TEXT NOT NULL DEFAULT 'pending',  -- pending|running|done|failed
    error_message   TEXT,
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_discovery_profile ON discovery_run(profile_id);
DROP TRIGGER IF EXISTS trg_discovery_updated_at ON discovery_run;
CREATE TRIGGER trg_discovery_updated_at BEFORE UPDATE ON discovery_run
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE IF NOT EXISTS company (
    id                BIGSERIAL PRIMARY KEY,
    profile_id        BIGINT NOT NULL REFERENCES profile(id) ON DELETE CASCADE,
    discovery_run_id  BIGINT REFERENCES discovery_run(id) ON DELETE SET NULL,
    name              TEXT NOT NULL,
    domain            TEXT,
    website           TEXT,
    country           TEXT,
    city              TEXT,
    sector            TEXT,                       -- 'software','finance','ai','fintech','healthtech',...
    description       TEXT,
    size_estimate     TEXT,                       -- 'small'|'medium'|'large'|'enterprise'
    relevance_score   INT,                        -- Claude'un verdiği 0-100
    contact_email     TEXT,
    linkedin_url      TEXT,
    careers_url       TEXT,
    status            TEXT NOT NULL DEFAULT 'discovered', -- discovered|approved|contacted|rejected
    notes             TEXT,
    raw               JSONB,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(profile_id, name, country)
);
CREATE INDEX IF NOT EXISTS idx_company_profile ON company(profile_id);
CREATE INDEX IF NOT EXISTS idx_company_status ON company(status);
CREATE INDEX IF NOT EXISTS idx_company_score ON company(relevance_score DESC NULLS LAST);
CREATE INDEX IF NOT EXISTS idx_company_country ON company(country);
DROP TRIGGER IF EXISTS trg_company_updated_at ON company;
CREATE TRIGGER trg_company_updated_at BEFORE UPDATE ON company
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE IF NOT EXISTS outreach (
    id                BIGSERIAL PRIMARY KEY,
    company_id        BIGINT NOT NULL REFERENCES company(id) ON DELETE CASCADE,
    cv_id             BIGINT REFERENCES cv(id) ON DELETE SET NULL,
    profile_id        BIGINT NOT NULL REFERENCES profile(id) ON DELETE CASCADE,
    subject           TEXT,
    cover_letter      TEXT,
    cover_letter_lang TEXT NOT NULL DEFAULT 'en',
    status            TEXT NOT NULL DEFAULT 'draft', -- draft|approved|sent|failed|responded
    sent_at           TIMESTAMPTZ,
    sent_to_email     TEXT,
    response_at       TIMESTAMPTZ,
    response_summary  TEXT,
    edited_by_user    BOOLEAN NOT NULL DEFAULT FALSE,
    error_message     TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_outreach_company ON outreach(company_id);
CREATE INDEX IF NOT EXISTS idx_outreach_status ON outreach(status);
DROP TRIGGER IF EXISTS trg_outreach_updated_at ON outreach;
CREATE TRIGGER trg_outreach_updated_at BEFORE UPDATE ON outreach
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
