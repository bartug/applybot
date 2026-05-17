package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bartug/applybot/backend/internal/models"
)

type RunRepo struct {
	pool *Pool
}

func NewRunRepo(p *Pool) *RunRepo { return &RunRepo{pool: p} }

func (r *RunRepo) Create(ctx context.Context, run *models.Run) error {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO run (profile_id, sources, status)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`, run.ProfileID, run.Sources, models.RunStatusPending)
	return row.Scan(&run.ID, &run.CreatedAt, &run.UpdatedAt)
}

func (r *RunRepo) UpdateStatus(ctx context.Context, id int64, status string, errMsg string) error {
	now := time.Now()
	var startedAt, completedAt *time.Time
	switch status {
	case models.RunStatusFetching:
		startedAt = &now
	case models.RunStatusDone, models.RunStatusFailed:
		completedAt = &now
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE run SET
			status = $1,
			error_message = NULLIF($2, ''),
			started_at = COALESCE($3, started_at),
			completed_at = COALESCE($4, completed_at)
		WHERE id = $5
	`, status, errMsg, startedAt, completedAt, id)
	return err
}

func (r *RunRepo) IncFetched(ctx context.Context, id int64, n int) error {
	_, err := r.pool.Exec(ctx, `UPDATE run SET jobs_fetched = jobs_fetched + $1 WHERE id = $2`, n, id)
	return err
}

func (r *RunRepo) IncMatched(ctx context.Context, id int64, n int) error {
	_, err := r.pool.Exec(ctx, `UPDATE run SET jobs_matched = jobs_matched + $1 WHERE id = $2`, n, id)
	return err
}

func (r *RunRepo) FindByID(ctx context.Context, id int64) (*models.Run, error) {
	run := &models.Run{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, profile_id, sources, status, jobs_fetched, jobs_matched,
		       COALESCE(error_message,''), started_at, completed_at, created_at, updated_at
		FROM run WHERE id = $1
	`, id).Scan(
		&run.ID, &run.ProfileID, &run.Sources, &run.Status, &run.JobsFetched, &run.JobsMatched,
		&run.ErrorMessage, &run.StartedAt, &run.CompletedAt, &run.CreatedAt, &run.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return run, err
}

func (r *RunRepo) List(ctx context.Context, limit int) ([]*models.Run, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, profile_id, sources, status, jobs_fetched, jobs_matched,
		       COALESCE(error_message,''), started_at, completed_at, created_at, updated_at
		FROM run ORDER BY created_at DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Run, 0, 8)
	for rows.Next() {
		run := &models.Run{}
		if err := rows.Scan(
			&run.ID, &run.ProfileID, &run.Sources, &run.Status, &run.JobsFetched, &run.JobsMatched,
			&run.ErrorMessage, &run.StartedAt, &run.CompletedAt, &run.CreatedAt, &run.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, run)
	}
	return out, rows.Err()
}

// ── JobRepo ──────────────────────────────────────────────────

type JobRepo struct {
	pool *Pool
}

func NewJobRepo(p *Pool) *JobRepo { return &JobRepo{pool: p} }

// BatchInsert efficient inserter with ON CONFLICT DO NOTHING (idempotent).
// Returns number of newly inserted rows.
func (r *JobRepo) BatchInsert(ctx context.Context, jobs []*models.Job) (int, error) {
	if len(jobs) == 0 {
		return 0, nil
	}
	inserted := 0
	for _, j := range jobs {
		tag, err := r.pool.Exec(ctx, `
			INSERT INTO job (run_id, source, external_id, title, company, location, remote,
			                 salary, language, description, url, contact_email, posted_at,
			                 raw, keywords, pre_score)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
			ON CONFLICT (run_id, source, external_id) DO NOTHING
		`,
			j.RunID, j.Source, j.ExternalID, j.Title, j.Company, j.Location, j.Remote,
			j.Salary, j.Language, j.Description, j.URL, j.ContactEmail, j.PostedAt,
			j.Raw, j.Keywords, j.PreScore,
		)
		if err != nil {
			return inserted, fmt.Errorf("insert job %s/%s: %w", j.Source, j.ExternalID, err)
		}
		inserted += int(tag.RowsAffected())
	}
	return inserted, nil
}

func (r *JobRepo) ListByRun(ctx context.Context, runID int64, limit int, offset int, sortByScore bool) ([]*models.Job, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	orderBy := "j.created_at DESC"
	if sortByScore {
		orderBy = "j.pre_score DESC NULLS LAST, j.created_at DESC"
	}
	q := `
		SELECT j.id, j.run_id, j.source, j.external_id, j.title,
		       COALESCE(j.company,''), COALESCE(j.location,''), j.remote,
		       j.salary, COALESCE(j.language,''), COALESCE(j.description,''),
		       COALESCE(j.url,''), COALESCE(j.contact_email,''), j.posted_at,
		       j.raw, j.keywords, j.pre_score, j.created_at
		FROM job j WHERE j.run_id = $1
		ORDER BY ` + orderBy + `
		LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, q, runID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Job, 0, limit)
	for rows.Next() {
		j := &models.Job{}
		if err := rows.Scan(
			&j.ID, &j.RunID, &j.Source, &j.ExternalID, &j.Title,
			&j.Company, &j.Location, &j.Remote,
			&j.Salary, &j.Language, &j.Description,
			&j.URL, &j.ContactEmail, &j.PostedAt,
			&j.Raw, &j.Keywords, &j.PreScore, &j.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

func (r *JobRepo) CountByRun(ctx context.Context, runID int64) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM job WHERE run_id = $1`, runID).Scan(&n)
	return n, err
}

func (r *JobRepo) FindByID(ctx context.Context, id int64) (*models.Job, error) {
	j := &models.Job{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, run_id, source, external_id, title,
		       COALESCE(company,''), COALESCE(location,''), remote,
		       salary, COALESCE(language,''), COALESCE(description,''),
		       COALESCE(url,''), COALESCE(contact_email,''), posted_at,
		       raw, keywords, pre_score, created_at
		FROM job WHERE id = $1
	`, id).Scan(
		&j.ID, &j.RunID, &j.Source, &j.ExternalID, &j.Title,
		&j.Company, &j.Location, &j.Remote,
		&j.Salary, &j.Language, &j.Description,
		&j.URL, &j.ContactEmail, &j.PostedAt,
		&j.Raw, &j.Keywords, &j.PreScore, &j.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return j, err
}

// helper for raw JSON (job listings)
var _ = json.Marshal
