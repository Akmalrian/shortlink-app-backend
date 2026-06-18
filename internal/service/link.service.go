package service

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"regexp"
	"strings"

	"shortlink-app-backend/internal/apperror"
	"shortlink-app-backend/internal/dto"
	"shortlink-app-backend/internal/model"
	"shortlink-app-backend/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	slugPattern   = regexp.MustCompile(`^[a-zA-Z0-9-]+$`)
	reservedSlugs = map[string]bool{
		"api":       true,
		"login":     true,
		"register":  true,
		"dashboard": true,
	}
	randomSlugCharset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
)

type LinkService struct {
	linkRepo *repository.LinkRepository
	db       *pgxpool.Pool
	baseURL  string
}

func NewLinkService(linkRepo *repository.LinkRepository, db *pgxpool.Pool, baseURL string) *LinkService {
	return &LinkService{linkRepo: linkRepo, db: db, baseURL: baseURL}
}

// CreateLink: cek ketersediaan slug + insert dibungkus 1 DB transaction.
func (ls *LinkService) CreateLink(ctx context.Context, userID int, req dto.CreateLinkRequest) (dto.LinkResponse, error) {
	if req.OriginalURL == "" {
		return dto.LinkResponse{}, apperror.ErrInvalidURL
	}

	tx, err := ls.db.Begin(ctx)
	if err != nil {
		return dto.LinkResponse{}, apperror.ErrInternalServer
	}
	defer tx.Rollback(ctx)

	slug := strings.TrimSpace(req.CustomSlug)

	if slug != "" {
		if err := validateSlug(slug); err != nil {
			return dto.LinkResponse{}, err
		}

		exists, err := ls.linkRepo.CheckSlugExist(ctx, tx, slug)
		if err != nil {
			return dto.LinkResponse{}, apperror.ErrInternalServer
		}
		if exists {
			return dto.LinkResponse{}, apperror.ErrSlugTaken
		}
	} else {
		generated, err := ls.generateUniqueSlug(ctx, tx)
		if err != nil {
			return dto.LinkResponse{}, apperror.ErrInternalServer
		}
		slug = generated
	}

	link := &model.Links{
		UserID:      userID,
		OriginalURL: req.OriginalURL,
		Slug:        slug,
	}

	if err := ls.linkRepo.CreateLink(ctx, tx, link); err != nil {
		return dto.LinkResponse{}, apperror.ErrInternalServer
	}

	if err := tx.Commit(ctx); err != nil {
		return dto.LinkResponse{}, apperror.ErrInternalServer
	}

	return dto.LinkResponse{
		ID:          link.ID,
		OriginalURL: link.OriginalURL,
		Slug:        link.Slug,
		ShortURL:    ls.baseURL + "/" + link.Slug,
		CreatedAt:   link.CreatedAt,
	}, nil
}

func (ls *LinkService) GetUserLinks(ctx context.Context, userID int) (dto.LinkListResponse, error) {
	links, err := ls.linkRepo.GetLinksByUser(ctx, ls.db, userID)
	if err != nil {
		return dto.LinkListResponse{}, apperror.ErrInternalServer
	}

	result := make([]dto.LinkResponse, 0, len(links))
	for _, l := range links {
		result = append(result, dto.LinkResponse{
			ID:          l.ID,
			OriginalURL: l.OriginalURL,
			Slug:        l.Slug,
			ShortURL:    ls.baseURL + "/" + l.Slug,
			CreatedAt:   l.CreatedAt,
		})
	}

	return dto.LinkListResponse{Links: result}, nil
}

func (ls *LinkService) DeleteLink(ctx context.Context, id, userID int) error {
	rows, err := ls.linkRepo.SoftDeleteLink(ctx, ls.db, id, userID)
	if err != nil {
		return apperror.ErrInternalServer
	}
	if rows == 0 {
		return apperror.ErrLinkNotFound
	}
	return nil
}

func (ls *LinkService) GetOriginalURL(ctx context.Context, slug string) (string, error) {
	link, err := ls.linkRepo.GetLinkBySlug(ctx, ls.db, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", apperror.ErrLinkNotFound
		}
		return "", apperror.ErrInternalServer
	}
	return link.OriginalURL, nil
}

func validateSlug(slug string) error {
	if len(slug) < 3 || len(slug) > 50 {
		return apperror.ErrSlugInvalid
	}
	if !slugPattern.MatchString(slug) {
		return apperror.ErrSlugInvalid
	}
	if reservedSlugs[strings.ToLower(slug)] {
		return apperror.ErrSlugReserved
	}
	return nil
}

func (ls *LinkService) generateUniqueSlug(ctx context.Context, tx repository.LinkDBTX) (string, error) {
	for i := 0; i < 5; i++ {
		candidate, err := randomSlug(7)
		if err != nil {
			return "", err
		}
		exists, err := ls.linkRepo.CheckSlugExist(ctx, tx, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return "", apperror.ErrInternalServer
}

func randomSlug(length int) (string, error) {
	result := make([]byte, length)
	max := big.NewInt(int64(len(randomSlugCharset)))

	for i := range result {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		result[i] = randomSlugCharset[n.Int64()]
	}

	return string(result), nil
}
