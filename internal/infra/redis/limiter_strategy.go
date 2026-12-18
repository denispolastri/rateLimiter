package redis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var allowRequestScript = redis.NewScript(`
if redis.call("EXISTS", KEYS[2]) == 1 then
	return 0
end

local count = redis.call("INCR", KEYS[1])
if count == 1 then
	redis.call("PEXPIRE", KEYS[1], ARGV[2])
end

if count > tonumber(ARGV[1]) then
	redis.call("SET", KEYS[2], "1", "PX", ARGV[3])
	return 0
end

return 1
`)

// LimiterStrategy aplica atomicamente limites por janela fixa e bloqueios temporários no Redis.
type LimiterStrategy struct {
	client redis.UniversalClient
	prefix string
}

// NewLimiterStrategy cria uma estratégia Redis com o cliente e o prefixo de chave informados.
func NewLimiterStrategy(client redis.UniversalClient) (*LimiterStrategy, error) {
	if client == nil {
		return nil, fmt.Errorf("Redis client is required")
	}
	return &LimiterStrategy{client: client, prefix: "rate-limiter:"}, nil
}

// Allow registra uma requisição e informa se o contador permanece dentro do limite.
func (s *LimiterStrategy) Allow(ctx context.Context, key string, limit int, window, blockDuration time.Duration) (bool, error) {
	if key == "" || limit <= 0 || window <= 0 || blockDuration <= 0 {
		return false, fmt.Errorf("key, limit, window, and block duration must be valid")
	}

	digest := sha256.Sum256([]byte(key))
	redisKey := s.prefix + hex.EncodeToString(digest[:])
	blockKey := redisKey + ":blocked"
	result, err := allowRequestScript.Run(
		ctx,
		s.client,
		[]string{redisKey, blockKey},
		limit,
		durationMilliseconds(window),
		durationMilliseconds(blockDuration),
	).Int()
	if err != nil {
		return false, fmt.Errorf("execute Redis rate limit script: %w", err)
	}
	return result == 1, nil
}

// durationMilliseconds arredonda durações positivas para a precisão de milissegundos do Redis.
func durationMilliseconds(duration time.Duration) int64 {
	milliseconds := duration.Milliseconds()
	if duration%time.Millisecond != 0 {
		milliseconds++
	}
	return milliseconds
}
