package server

import "errors"

var (
	ErrSKUNotFound        = errors.New("sku not found")
	ErrUserNotOwnedServer = errors.New("user not owned server")
	ErrServerNotFound     = errors.New("server not found")
	ErrInfraTimeout       = errors.New("infrastructure service timed out")
	ErrInfraUnavailable   = errors.New("infrastructure service unavailable")
	ErrInfraClientError   = errors.New("infrastructure client error")
)
