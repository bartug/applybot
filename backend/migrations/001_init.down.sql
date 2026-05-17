DROP TRIGGER IF EXISTS trg_profile_updated_at ON profile;
DROP TRIGGER IF EXISTS trg_cv_updated_at ON cv;
DROP FUNCTION IF EXISTS set_updated_at();
DROP TABLE IF EXISTS profile;
DROP TABLE IF EXISTS cv;
