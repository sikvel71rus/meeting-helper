package service

import "errors"

var (
	ErrInvalidUser       = errors.New("invalid user")
	ErrUnsupportedFile   = errors.New("unsupported file")
	ErrFileTooLarge      = errors.New("file too large")
	ErrClientUnavailable = errors.New("client unavailable")
	ErrNoContext         = errors.New("no meeting context found")
)
