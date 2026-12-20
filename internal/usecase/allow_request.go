package usecase

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/denispolastri/rateLimiter/internal/entity"
)

// AllowRequest aplica a precedência do token e delega a contagem à estratégia.
type AllowRequest struct {
	strategy      entity.RateLimitStrategy
	ipLimit       int
	tokenLimits   map[string]int
	blockDuration time.Duration
	logger        *log.Logger
}

// NewAllowRequest cria o caso de uso com políticas globais e específicas por token.
func NewAllowRequest(strategy entity.RateLimitStrategy, ipLimit int, tokenLimits map[string]int, blockDuration time.Duration, logger *log.Logger) (*AllowRequest, error) {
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
		logger:        defaultLogger(logger),
	}, nil
}

// Execute permite ou bloqueia uma requisição, priorizando a política de token configurada.
func (a *AllowRequest) Execute(ctx context.Context, ip, token string) (bool, error) {
	if ip == "" {
		a.logger.Printf("rate limit request rejected: request IP is required")
		return false, fmt.Errorf("request IP is required")
	}

	key := "ip:" + ip
	limit := a.ipLimit
	source := "ip"
	if tokenLimit, configured := a.tokenLimits[token]; token != "" && configured {
		key = "token:" + token
		limit = tokenLimit
		source = "token"
	}

	window := time.Second
	a.logger.Printf("rate limit policy selected: source=%s, limit=%d, window=%s, block duration=%s", source, limit, window, a.blockDuration)
	allowed, err := a.strategy.Allow(ctx, key, limit, window, a.blockDuration)
	if err != nil {
		a.logger.Printf("rate limit strategy failed: source=%s, error=%v", source, err)
		return false, err
	}
	a.logger.Printf("rate limit decision: source=%s, allowed=%t", source, allowed)
	return allowed, nil
}

func defaultLogger(logger *log.Logger) *log.Logger {
	if logger == nil {
		return log.Default()
	}
	return logger
}
