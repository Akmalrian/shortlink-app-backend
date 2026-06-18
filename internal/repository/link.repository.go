package repository

import (
	"context"

	"shortlink-app-backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// LinkDBTX dipenuhi oleh *pgxpool.Pool maupun pgx.Tx,
// jadi method repository bisa jalan standalone atau di dalam transaction.
type LinkDBTX interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

type LinkRepository struct{}

func NewLinkRepository() *LinkRepository {
	return &LinkRepository{}
}

func (r *LinkRepository) CreateLink(ctx context.Context, tx LinkDBTX, link *model.Links) error {
	const q = `
		INSERT INTO links (user_id, original_url, slug)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	return tx.QueryRow(ctx, q, link.UserID, link.OriginalURL, link.Slug).
		Scan(&link.ID, &link.CreatedAt)
}

func (r *LinkRepository) CheckSlugExist(ctx context.Context, tx LinkDBTX, slug string) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM links WHERE slug = $1 AND deleted_at IS NULL)`
	var exists bool
	err := tx.QueryRow(ctx, q, slug).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (r *LinkRepository) GetLinksByUser(ctx context.Context, tx LinkDBTX, userID int) ([]model.Links, error) {
	const q = `
		SELECT id, user_id, original_url, slug, created_at, deleted_at
		FROM links
		WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC
	`
	rows, err := tx.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []model.Links
	for rows.Next() {
		var l model.Links
		if err := rows.Scan(&l.ID, &l.UserID, &l.OriginalURL, &l.Slug, &l.CreatedAt, &l.DeletedAt); err != nil {
			return nil, err
		}
		links = append(links, l)
	}
	return links, rows.Err()
}

func (r *LinkRepository) GetLinkBySlug(ctx context.Context, tx LinkDBTX, slug string) (*model.Links, error) {
	const q = `
		SELECT id, user_id, original_url, slug, created_at, deleted_at
		FROM links
		WHERE slug = $1 AND deleted_at IS NULL
	`
	var l model.Links
	err := tx.QueryRow(ctx, q, slug).Scan(&l.ID, &l.UserID, &l.OriginalURL, &l.Slug, &l.CreatedAt, &l.DeletedAt)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *LinkRepository) SoftDeleteLink(ctx context.Context, tx LinkDBTX, id, userID int) (int64, error) {
	const q = `
		UPDATE links
		SET deleted_at = now()
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
	`
	tag, err := tx.Exec(ctx, q, id, userID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
