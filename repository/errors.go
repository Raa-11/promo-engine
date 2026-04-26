package repository

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrExpired      = errors.New("expired")
	ErrLimitReached = errors.New("limit reached")
	ErrConflict     = errors.New("conflict")
)
