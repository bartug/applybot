package db

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/bartug/applybot/backend/internal/models"
)

// ── DiscoveryRunRepo ────────────────────────────────────────────

type DiscoveryRunRepo struct {
	pool *Pool
}

func NewDiscoveryRunRepo(p *Pool) *DiscoveryRunRepo { return &DiscoveryRunRepo{pool: p} }

func (r *DiscoveryRunRepo) Create(ctx context.Context, d *models.DiscoveryRun) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO discovery_run (profile_id, countries, sectors, target_count, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`, d.ProfileID, d.Countries, d.Sectors, d.TargetCount, models.DiscoveryStatusPending).
		Scan(&d.ID, &d.CreatedAt, &d.UpdatedAt)
}

func (r *DiscoveryRunRepo) UpdateStatus(ctx context.Context, id int64, status string, errMsg string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE discovery_run SET
			status = $1,
			error_message = NULLIF($2, ''),
			started_at = CASE WHEN $1 = 'running' AND started_at IS NULL THEN NOW() ELSE started_at END,
			completed_at = CASE WHEN $1 IN ('done','failed') THEN NOW() ELSE completed_at END
		WHERE id = $3
	`, status, errMsg, id)
	return err
}

func (r *DiscoveryRunRepo) SetCount(ctx context.Context, id int64, n int) error {
	_, err := r.pool.Exec(ctx, `UPDATE discovery_run SET companies_found = $1 WHERE id = $2`, n, id)
	return err
}

func (r *DiscoveryRunRepo) FindByID(ctx context.Context, id int64) (*models.DiscoveryRun, error) {
	d := &models.DiscoveryRun{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, profile_id, countries, sectors, target_count, companies_found,
		       status, COALESCE(error_message,''), started_at, completed_at, created_at, updated_at
		FROM discovery_run WHERE id = $1
	`, id).Scan(
		&d.ID, &d.ProfileID, &d.Countries, &d.Sectors, &d.TargetCount, &d.CompaniesFound,
		&d.Status, &d.ErrorMessage, &d.StartedAt, &d.CompletedAt, &d.CreatedAt, &d.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return d, err
}

func (r *DiscoveryRunRepo) List(ctx context.Context, limit int) ([]*models.DiscoveryRun, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, profile_id, countries, sectors, target_count, companies_found,
		       status, COALESCE(error_message,''), started_at, completed_at, created_at, updated_at
		FROM discovery_run ORDER BY created_at DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.DiscoveryRun, 0, 8)
	for rows.Next() {
		d := &models.DiscoveryRun{}
		if err := rows.Scan(
			&d.ID, &d.ProfileID, &d.Countries, &d.Sectors, &d.TargetCount, &d.CompaniesFound,
			&d.Status, &d.ErrorMessage, &d.StartedAt, &d.CompletedAt, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ── CompanyRepo ─────────────────────────────────────────────────

type CompanyRepo struct {
	pool *Pool
}

func NewCompanyRepo(p *Pool) *CompanyRepo { return &CompanyRepo{pool: p} }

// Upsert inserts or updates by (profile_id, name, country). Returns inserted bool.
func (r *CompanyRepo) Upsert(ctx context.Context, c *models.Company) (bool, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO company (profile_id, discovery_run_id, name, domain, website, country, city,
		                     sector, description, size_estimate, relevance_score, contact_email,
		                     linkedin_url, careers_url, status, raw)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		ON CONFLICT (profile_id, name, country) DO UPDATE SET
			discovery_run_id = EXCLUDED.discovery_run_id,
			domain = COALESCE(NULLIF(EXCLUDED.domain,''), company.domain),
			website = COALESCE(NULLIF(EXCLUDED.website,''), company.website),
			city = COALESCE(NULLIF(EXCLUDED.city,''), company.city),
			sector = COALESCE(NULLIF(EXCLUDED.sector,''), company.sector),
			description = COALESCE(NULLIF(EXCLUDED.description,''), company.description),
			size_estimate = COALESCE(NULLIF(EXCLUDED.size_estimate,''), company.size_estimate),
			relevance_score = COALESCE(EXCLUDED.relevance_score, company.relevance_score),
			contact_email = COALESCE(NULLIF(EXCLUDED.contact_email,''), company.contact_email),
			linkedin_url = COALESCE(NULLIF(EXCLUDED.linkedin_url,''), company.linkedin_url),
			careers_url = COALESCE(NULLIF(EXCLUDED.careers_url,''), company.careers_url),
			raw = EXCLUDED.raw
		RETURNING id, created_at, updated_at, (xmax = 0) AS inserted
	`,
		c.ProfileID, c.DiscoveryRunID, c.Name, c.Domain, c.Website, c.Country, c.City,
		c.Sector, c.Description, c.SizeEstimate, c.RelevanceScore, c.ContactEmail,
		c.LinkedinURL, c.CareersURL, c.Status, c.Raw,
	)
	var inserted bool
	err := row.Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt, &inserted)
	return inserted, err
}

func (r *CompanyRepo) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.pool.Exec(ctx, `UPDATE company SET status = $1 WHERE id = $2`, status, id)
	return err
}

func (r *CompanyRepo) UpdateEditable(ctx context.Context, c *models.Company) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE company SET
			contact_email = $1,
			linkedin_url = $2,
			careers_url = $3,
			notes = $4,
			status = $5
		WHERE id = $6
	`, c.ContactEmail, c.LinkedinURL, c.CareersURL, c.Notes, c.Status, c.ID)
	return err
}

func (r *CompanyRepo) FindByID(ctx context.Context, id int64) (*models.Company, error) {
	c := &models.Company{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, profile_id, discovery_run_id, name, COALESCE(domain,''), COALESCE(website,''),
		       COALESCE(country,''), COALESCE(city,''), COALESCE(sector,''),
		       COALESCE(description,''), COALESCE(size_estimate,''), relevance_score,
		       COALESCE(contact_email,''), COALESCE(linkedin_url,''), COALESCE(careers_url,''),
		       status, COALESCE(notes,''), raw, created_at, updated_at
		FROM company WHERE id = $1
	`, id).Scan(
		&c.ID, &c.ProfileID, &c.DiscoveryRunID, &c.Name, &c.Domain, &c.Website,
		&c.Country, &c.City, &c.Sector, &c.Description, &c.SizeEstimate, &c.RelevanceScore,
		&c.ContactEmail, &c.LinkedinURL, &c.CareersURL, &c.Status, &c.Notes, &c.Raw,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

// CompanyListFilter — list filtreleme parametreleri.
type CompanyListFilter struct {
	ProfileID      *int64
	DiscoveryRunID *int64
	Status         string
	Country        string
	MinScore       int
	Limit          int
	Offset         int
}

func (r *CompanyRepo) List(ctx context.Context, f CompanyListFilter) ([]*models.Company, error) {
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 100
	}
	var (
		conds []string
		args  []any
	)
	add := func(s string, v any) {
		args = append(args, v)
		conds = append(conds, replacePlaceholder(s, len(args)))
	}
	if f.ProfileID != nil {
		add("profile_id = $?", *f.ProfileID)
	}
	if f.DiscoveryRunID != nil {
		add("discovery_run_id = $?", *f.DiscoveryRunID)
	}
	if f.Status != "" {
		add("status = $?", f.Status)
	}
	if f.Country != "" {
		add("country = $?", f.Country)
	}
	if f.MinScore > 0 {
		add("relevance_score >= $?", f.MinScore)
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	args = append(args, f.Limit, f.Offset)
	q := `
		SELECT id, profile_id, discovery_run_id, name, COALESCE(domain,''), COALESCE(website,''),
		       COALESCE(country,''), COALESCE(city,''), COALESCE(sector,''),
		       COALESCE(description,''), COALESCE(size_estimate,''), relevance_score,
		       COALESCE(contact_email,''), COALESCE(linkedin_url,''), COALESCE(careers_url,''),
		       status, COALESCE(notes,''), raw, created_at, updated_at
		FROM company ` + where + `
		ORDER BY relevance_score DESC NULLS LAST, created_at DESC
		LIMIT $` + nDollar(len(args)-1) + ` OFFSET $` + nDollar(len(args))

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Company, 0, 16)
	for rows.Next() {
		c := &models.Company{}
		if err := rows.Scan(
			&c.ID, &c.ProfileID, &c.DiscoveryRunID, &c.Name, &c.Domain, &c.Website,
			&c.Country, &c.City, &c.Sector, &c.Description, &c.SizeEstimate, &c.RelevanceScore,
			&c.ContactEmail, &c.LinkedinURL, &c.CareersURL, &c.Status, &c.Notes, &c.Raw,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *CompanyRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM company WHERE id = $1`, id)
	return err
}

// ── OutreachRepo ────────────────────────────────────────────────

type OutreachRepo struct {
	pool *Pool
}

func NewOutreachRepo(p *Pool) *OutreachRepo { return &OutreachRepo{pool: p} }

func (r *OutreachRepo) Create(ctx context.Context, o *models.Outreach) error {
	if o.CoverLetterLang == "" {
		o.CoverLetterLang = "en"
	}
	if o.Status == "" {
		o.Status = models.OutreachStatusDraft
	}
	return r.pool.QueryRow(ctx, `
		INSERT INTO outreach (company_id, cv_id, profile_id, subject, cover_letter,
		                      cover_letter_lang, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`, o.CompanyID, o.CVID, o.ProfileID, o.Subject, o.CoverLetter, o.CoverLetterLang, o.Status).
		Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
}

func (r *OutreachRepo) Update(ctx context.Context, o *models.Outreach) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE outreach SET
			subject = $1, cover_letter = $2, cover_letter_lang = $3,
			status = $4, edited_by_user = $5, sent_to_email = $6
		WHERE id = $7
	`, o.Subject, o.CoverLetter, o.CoverLetterLang, o.Status, o.EditedByUser, o.SentToEmail, o.ID)
	return err
}

func (r *OutreachRepo) MarkSent(ctx context.Context, id int64, email string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE outreach SET status = 'sent', sent_at = NOW(), sent_to_email = $1
		WHERE id = $2
	`, email, id)
	return err
}

func (r *OutreachRepo) MarkFailed(ctx context.Context, id int64, errMsg string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE outreach SET status = 'failed', error_message = $1 WHERE id = $2
	`, errMsg, id)
	return err
}

func (r *OutreachRepo) FindByID(ctx context.Context, id int64) (*models.Outreach, error) {
	o := &models.Outreach{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, company_id, cv_id, profile_id, COALESCE(subject,''), COALESCE(cover_letter,''),
		       cover_letter_lang, status, sent_at, COALESCE(sent_to_email,''), response_at,
		       COALESCE(response_summary,''), edited_by_user, COALESCE(error_message,''),
		       created_at, updated_at
		FROM outreach WHERE id = $1
	`, id).Scan(
		&o.ID, &o.CompanyID, &o.CVID, &o.ProfileID, &o.Subject, &o.CoverLetter,
		&o.CoverLetterLang, &o.Status, &o.SentAt, &o.SentToEmail, &o.ResponseAt,
		&o.ResponseSummary, &o.EditedByUser, &o.ErrorMessage, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return o, err
}

func (r *OutreachRepo) FindByCompany(ctx context.Context, companyID int64) (*models.Outreach, error) {
	o := &models.Outreach{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, company_id, cv_id, profile_id, COALESCE(subject,''), COALESCE(cover_letter,''),
		       cover_letter_lang, status, sent_at, COALESCE(sent_to_email,''), response_at,
		       COALESCE(response_summary,''), edited_by_user, COALESCE(error_message,''),
		       created_at, updated_at
		FROM outreach WHERE company_id = $1 ORDER BY created_at DESC LIMIT 1
	`, companyID).Scan(
		&o.ID, &o.CompanyID, &o.CVID, &o.ProfileID, &o.Subject, &o.CoverLetter,
		&o.CoverLetterLang, &o.Status, &o.SentAt, &o.SentToEmail, &o.ResponseAt,
		&o.ResponseSummary, &o.EditedByUser, &o.ErrorMessage, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return o, err
}

// ── helpers (build dynamic WHERE) ───────────────────────────────

func replacePlaceholder(template string, n int) string {
	// $? → $N
	return strings.Replace(template, "$?", "$"+nDollar(n), 1)
}
func nDollar(n int) string {
	// Hızlı int→string
	if n < 10 {
		return string([]byte{'0' + byte(n)})
	}
	// Daha büyükler için strconv'a düş
	return formatInt(n)
}
func formatInt(n int) string {
	// minimal
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
