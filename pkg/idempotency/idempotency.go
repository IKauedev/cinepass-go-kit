package idempotency

import (
	"context"
	"errors"
	"time"

	"github.com/cineplus/cinepass-go-kit/pkg/redis"
)

const defaultTTL = 24 * time.Hour

// ErrDuplicateRequest is returned when a request key was already processed.
var ErrDuplicateRequest = errors.New("idempotency: duplicate request")

// Guard ensures idempotent processing using Redis as the store.
type Guard struct {
	client *redis.Client
	ttl    time.Duration
}

// New creates a new idempotency Guard.
func New(client *redis.Client, ttl time.Duration) *Guard {
	if ttl == 0 {
		ttl = defaultTTL
	}
	return &Guard{client: client, ttl: ttl}
}

// Acquire attempts to register an idempotency key.
// Returns ErrDuplicateRequest if the key already exists.
func (g *Guard) Acquire(ctx context.Context, key string) error {
	exists, err := g.client.Exists(ctx, key)
	if err != nil {
		return err
	}
	if exists {
		return ErrDuplicateRequest
	}
	return g.client.Set(ctx, key, "1", g.ttl)
}

// Release removes an idempotency key (e.g., on rollback).
func (g *Guard) Release(ctx context.Context, key string) error {
	return g.client.Delete(ctx, key)
}
