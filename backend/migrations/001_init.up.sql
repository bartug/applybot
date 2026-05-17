-- 001_init: cv + profile tabloları

CREATE TABLE IF NOT EXISTS cv (
    id              BIGSERIAL PRIMARY KEY,
    file_name       TEXT NOT NULL,
    file_path       TEXT NOT NULL,
    file_hash       TEXT NOT NULL UNIQUE,
    file_size       BIGINT NOT NULL,
    mime_type       TEXT,
    parsed_json     JSONB,             -- structured CV: skills, experience, education, languages
    parse_status    TEXT NOT NULL DEFAULT 'pending',  -- pending | done | failed
    parse_error     TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cv_status ON cv(parse_status);

CREATE TABLE IF NOT EXISTS profile (
    id                    BIGSERIAL PRIMARY KEY,
    cv_id                 BIGINT REFERENCES cv(id) ON DELETE SET NULL,
    name                  TEXT NOT NULL,
    category              TEXT NOT NULL,           -- dev | analyst | product | project | data | design | other
    target_roles          TEXT[] NOT NULL DEFAULT '{}',
    locations             TEXT[] NOT NULL DEFAULT '{}',  -- 'remote', 'europe', country/city codes
    languages             TEXT[] NOT NULL DEFAULT '{}',
    salary_min            INT,
    salary_max            INT,
    must_have_skills      TEXT[] NOT NULL DEFAULT '{}',
    nice_to_have          TEXT[] NOT NULL DEFAULT '{}',
    immigration_friendly  BOOLEAN NOT NULL DEFAULT FALSE,
    contact_email         TEXT,
    cover_letter_lang     TEXT NOT NULL DEFAULT 'en',
    extra                 JSONB,
    is_active             BOOLEAN NOT NULL DEFAULT TRUE,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_profile_active ON profile(is_active);
CREATE INDEX IF NOT EXISTS idx_profile_cv ON profile(cv_id);

-- trigger: updated_at otomatik güncelle
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_cv_updated_at ON cv;
CREATE TRIGGER trg_cv_updated_at BEFORE UPDATE ON cv FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_profile_updated_at ON profile;
CREATE TRIGGER trg_profile_updated_at BEFORE UPDATE ON profile FOR EACH ROW EXECUTE FUNCTION set_updated_at();
