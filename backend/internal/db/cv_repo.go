package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/bartug/applybot/backend/internal/models"
)

// CVRepo provides CRUD for cv table.
type CVRepo struct {
	pool *Pool
}

func NewCVRepo(p *Pool) *CVRepo { return &CVRepo{pool: p} }

// Insert a new CV with parse_status='pending'.
// Returns the created CV including its DB id.
func (r *CVRepo) Insert(ctx context.Context, c *models.CV) error {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO cv (file_name, file_path, file_hash, file_size, mime_type, parse_status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`, c.FileName, c.FilePath, c.FileHash, c.FileSize, c.MimeType, "pending")

	return row.Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

// FindByHash returns the CV if a record with the same hash exists.
func (r *CVRepo) FindByHash(ctx context.Context, hash string) (*models.CV, error) {
	c := &models.CV{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, file_name, file_path, file_hash, file_size, COALESCE(mime_type,''),
		       parsed_json, parse_status, COALESCE(parse_error,''), created_at, updated_at
		FROM cv WHERE file_hash = $1
	`, hash).Scan(
		&c.ID, &c.FileName, &c.FilePath, &c.FileHash, &c.FileSize, &c.MimeType,
		&c.ParsedJSON, &c.ParseStatus, &c.ParseError, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

// FindByID returns the CV.
func (r *CVRepo) FindByID(ctx context.Context, id int64) (*models.CV, error) {
	c := &models.CV{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, file_name, file_path, file_hash, file_size, COALESCE(mime_type,''),
		       parsed_json, parse_status, COALESCE(parse_error,''), created_at, updated_at
		FROM cv WHERE id = $1
	`, id).Scan(
		&c.ID, &c.FileName, &c.FilePath, &c.FileHash, &c.FileSize, &c.MimeType,
		&c.ParsedJSON, &c.ParseStatus, &c.ParseError, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

// List newest first.
func (r *CVRepo) List(ctx context.Context, limit int) ([]*models.CV, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, file_name, file_path, file_hash, file_size, COALESCE(mime_type,''),
		       parsed_json, parse_status, COALESCE(parse_error,''), created_at, updated_at
		FROM cv ORDER BY created_at DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.CV, 0, 8)
	for rows.Next() {
		c := &models.CV{}
		if err := rows.Scan(
			&c.ID, &c.FileName, &c.FilePath, &c.FileHash, &c.FileSize, &c.MimeType,
			&c.ParsedJSON, &c.ParseStatus, &c.ParseError, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpdateParsed marks CV as parsed and stores the structured JSON.
func (r *CVRepo) UpdateParsed(ctx context.Context, id int64, parsed *models.ParsedCV) error {
	b, err := json.Marshal(parsed)
	if err != nil {
		return fmt.Errorf("marshal parsed: %w", err)
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE cv SET parsed_json = $1, parse_status = 'done', parse_error = NULL
		WHERE id = $2
	`, b, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("cv not found")
	}
	return nil
}

// UpdateParseFailed records a parse error.
func (r *CVRepo) UpdateParseFailed(ctx context.Context, id int64, errMsg string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE cv SET parse_status = 'failed', parse_error = $1 WHERE id = $2
	`, errMsg, id)
	return err
}

// Delete a CV (does not delete the underlying file).
func (r *CVRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM cv WHERE id = $1`, id)
	return err
}
