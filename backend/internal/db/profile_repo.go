package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/bartug/applybot/backend/internal/models"
)

type ProfileRepo struct {
	pool *Pool
}

func NewProfileRepo(p *Pool) *ProfileRepo { return &ProfileRepo{pool: p} }

func (r *ProfileRepo) Insert(ctx context.Context, p *models.Profile) error {
	if p.CoverLetterLang == "" {
		p.CoverLetterLang = "en"
	}
	row := r.pool.QueryRow(ctx, `
		INSERT INTO profile (
			cv_id, name, category, target_roles, locations, languages,
			salary_min, salary_max, must_have_skills, nice_to_have,
			immigration_friendly, contact_email, cover_letter_lang, extra, is_active
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, created_at, updated_at
	`,
		p.CVID, p.Name, p.Category, p.TargetRoles, p.Locations, p.Languages,
		p.SalaryMin, p.SalaryMax, p.MustHaveSkills, p.NiceToHave,
		p.ImmigrationFriendly, p.ContactEmail, p.CoverLetterLang, p.Extra, true,
	)
	return row.Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *ProfileRepo) Update(ctx context.Context, p *models.Profile) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE profile SET
			cv_id = $2, name = $3, category = $4, target_roles = $5, locations = $6, languages = $7,
			salary_min = $8, salary_max = $9, must_have_skills = $10, nice_to_have = $11,
			immigration_friendly = $12, contact_email = $13, cover_letter_lang = $14,
			extra = $15, is_active = $16
		WHERE id = $1
	`,
		p.ID, p.CVID, p.Name, p.Category, p.TargetRoles, p.Locations, p.Languages,
		p.SalaryMin, p.SalaryMax, p.MustHaveSkills, p.NiceToHave,
		p.ImmigrationFriendly, p.ContactEmail, p.CoverLetterLang, p.Extra, p.IsActive,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("profile not found")
	}
	return nil
}

func (r *ProfileRepo) FindByID(ctx context.Context, id int64) (*models.Profile, error) {
	p := &models.Profile{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, cv_id, name, category, target_roles, locations, languages,
		       salary_min, salary_max, must_have_skills, nice_to_have,
		       immigration_friendly, COALESCE(contact_email, ''), cover_letter_lang,
		       extra, is_active, created_at, updated_at
		FROM profile WHERE id = $1
	`, id).Scan(
		&p.ID, &p.CVID, &p.Name, &p.Category, &p.TargetRoles, &p.Locations, &p.Languages,
		&p.SalaryMin, &p.SalaryMax, &p.MustHaveSkills, &p.NiceToHave,
		&p.ImmigrationFriendly, &p.ContactEmail, &p.CoverLetterLang,
		&p.Extra, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func (r *ProfileRepo) List(ctx context.Context) ([]*models.Profile, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, cv_id, name, category, target_roles, locations, languages,
		       salary_min, salary_max, must_have_skills, nice_to_have,
		       immigration_friendly, COALESCE(contact_email, ''), cover_letter_lang,
		       extra, is_active, created_at, updated_at
		FROM profile ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Profile, 0, 4)
	for rows.Next() {
		p := &models.Profile{}
		if err := rows.Scan(
			&p.ID, &p.CVID, &p.Name, &p.Category, &p.TargetRoles, &p.Locations, &p.Languages,
			&p.SalaryMin, &p.SalaryMax, &p.MustHaveSkills, &p.NiceToHave,
			&p.ImmigrationFriendly, &p.ContactEmail, &p.CoverLetterLang,
			&p.Extra, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *ProfileRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM profile WHERE id = $1`, id)
	return err
}
