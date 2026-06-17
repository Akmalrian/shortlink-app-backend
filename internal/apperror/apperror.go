package apperror

import "errors"

var (
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrInvalidEmail        = errors.New("invalid email format")
	ErrInvalidPassword     = errors.New("password must be at least 8 characters")
	ErrCredentialsRequired = errors.New("email and password are required")
	ErrUserNotFound        = errors.New("user not found")
	ErrEmailRegistered     = errors.New("email is already registered")
	ErrInternalServer      = errors.New("internal server error")
	ErrUnauthorized        = errors.New("unauthorized")

	ErrInvalidURL   = errors.New("original url is invalid")
	ErrSlugInvalid  = errors.New("slug must be 3-50 characters, alphanumeric and hyphens only")
	ErrSlugReserved = errors.New("slug is a reserved word")
	ErrSlugTaken    = errors.New("slug is already taken")
	ErrLinkNotFound = errors.New("link not found")
)
