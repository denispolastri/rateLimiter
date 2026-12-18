package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/denispolastri/rateLimiter/internal/entity"
)

// AllowRequest aplica a precedência do token e delega a contagem atômica à estratégia.
type AllowRequest struct {
	strategy      entity.RateLimitStrategy
	ipLimit       int
	tokenLimits   map[string]int
	blockDuration time.Duration
}

// NewAllowRequest cria o caso de uso com políticas globais e específicas por token.
func NewAllowRequest(strategy entity.RateLimitStrategy, ipLimit int, tokenLimits map[string]int, blockDuration time.Duration) (*AllowRequest, error) {
	if strategy == nil {
		return nil, fmt.Errorf("rate limit strategy is required")
	}
	if ipLimit <= 0 {
		return nil, fmt.Errorf("IP limit must be positive")
	}
	if blockDuration <= 0 {
		return nil, fmt.Errorf("block duration must be positive")
	}

	limits := make(map[string]int, len(tokenLimits))
	for token, limit := range tokenLimits {
		if token == "" || limit <= 0 {
			return nil, fmt.Errorf("token limits require non-empty tokens and positive limits")
		}
		limits[token] = limit
	}

	return &AllowRequest{
		strategy:      strategy,
		ipLimit:       ipLimit,
		tokenLimits:   limits,
		blockDuration: blockDuration,
	}, nil
}

// Execute permite ou bloqueia uma requisição, priorizando a política de token configurada.
func (a *AllowRequest) Execute(ctx context.Context, ip, token string) (bool, error) {
	if ip == "" {
		return false, fmt.Errorf("request IP is required")
	}

	key := "ip:" + ip
	limit := a.ipLimit
	if tokenLimit, configured := a.tokenLimits[token]; token != "" && configured {
		key = "token:" + token
		limit = tokenLimit
	}

	return a.strategy.Allow(ctx, key, limit, time.Second, a.blockDuration)
}
