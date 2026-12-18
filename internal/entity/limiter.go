package entity

import (
	"context"
	"time"
)

// RateLimitStrategy verifica e registra atomicamente uma requisição para uma chave.
type RateLimitStrategy interface {
	Allow(ctx context.Context, key string, limit int, window, blockDuration time.Duration) (bool, error)
}
