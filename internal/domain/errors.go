package domain

import "errors"

var (
	// Generic errors
	ErrInternal = errors.New("internal server error")
	ErrNotFound = errors.New("resource not found")

	// Auth errors
	ErrEmailConflict      = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUnauthorized       = errors.New("unauthorized access")
	ErrUnverifiedEmail    = errors.New("please verify your email address")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrIncorrectPassword  = errors.New("incorrect password")

	// User errors
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidFile  = errors.New("invalid file type or content")
)
