package model

import "time"

type Links struct {
	ID          int        `db:"id"`
	UserID      int        `db:"user_id"`
	OriginalURL string     `db:"original_url"`
	Slug        string     `db:"slug"`
	CreatedAt   time.Time  `db:"created_at"`
	DeletedAt   *time.Time `db:"deleted_at"`
}
