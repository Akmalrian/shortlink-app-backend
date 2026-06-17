package dto

import "time"

type CreateLinkRequest struct {
	OriginalURL string `json:"original_url" binding:"required,url"`
	CustomSlug  string `json:"custom_slug,omitempty"`
}

type LinkResponse struct {
	ID          int       `json:"id"`
	OriginalURL string    `json:"original_url"`
	Slug        string    `json:"slug"`
	ShortURL    string    `json:"short_url"`
	CreatedAt   time.Time `json:"created_at"`
}

type LinkListResponse struct {
	Links []LinkResponse `json:"links"`
}
