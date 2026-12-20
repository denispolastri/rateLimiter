package redis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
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
	return -count
end

return count
`)

// LimiterStrategy aplica limites por janela fixa e bloqueios temporários no Redis.
type LimiterStrategy struct {
	client redis.UniversalClient
	prefix string
	logger *log.Logger
}

// NewLimiterStrategy cria uma estratégia Redis com o cliente e o prefixo de chave informados.
func NewLimiterStrategy(client redis.UniversalClient, logger *log.Logger) (*LimiterStrategy, error) {
	if client == nil {
		return nil, fmt.Errorf("Redis client is required")
	}
	if logger == nil {
		logger = log.Default()
	}
	return &LimiterStrategy{client: client, prefix: "rate-limiter:", logger: logger}, nil
}

// Allow registra uma requisição e informa se o contador permanece dentro do limite.
func (s *LimiterStrategy) Allow(ctx context.Context, key string, limit int, window, blockDuration time.Duration) (bool, error) {
	if key == "" || limit <= 0 || window <= 0 || blockDuration <= 0 {
		s.logger.Printf("Redis rate-limit operation rejected: key, limit, window, and block duration must be valid")
		return false, fmt.Errorf("key, limit, window, and block duration must be valid")
	}

	digest := sha256.Sum256([]byte(key))
	keyID := hex.EncodeToString(digest[:])[:12]
	redisKey := s.prefix + hex.EncodeToString(digest[:])
	blockKey := redisKey + ":blocked"
	s.logger.Printf("Redis rate-limit check started: key_id=%s, limit=%d, window=%s, block duration=%s", keyID, limit, window, blockDuration)
	result, err := allowRequestScript.Run(
		ctx,
		s.client,
		[]string{redisKey, blockKey},
		limit,
		durationMilliseconds(window),
		durationMilliseconds(blockDuration),
	).Int()
	if err != nil {
		s.logger.Printf("Redis rate-limit check failed: key_id=%s, error=%v", keyID, err)
		return false, fmt.Errorf("execute Redis rate limit script: %w", err)
	}
	switch {
	case result == 0:
		s.logger.Printf("Redis request denied: key_id=%s, active block exists", keyID)
		return false, nil
	case result < 0:
		s.logger.Printf("Redis counter incremented: key_id=%s, count=%d", keyID, -result)
		s.logger.Printf("Redis block applied: key_id=%s, duration=%s", keyID, blockDuration)
		return false, nil
	default:
		if result == 1 {
			s.logger.Printf("Redis counter created and window expiry set: key_id=%s, count=%d, window=%s", keyID, result, window)
		} else {
			s.logger.Printf("Redis counter incremented: key_id=%s, count=%d", keyID, result)
		}
		s.logger.Printf("Redis request allowed: key_id=%s, count=%d", keyID, result)
		return true, nil
	}
}

// durationMilliseconds arredonda durações positivas para a precisão de milissegundos do Redis.
func durationMilliseconds(duration time.Duration) int64 {
	milliseconds := duration.Milliseconds()
	if duration%time.Millisecond != 0 {
		milliseconds++
	}
	return milliseconds
}
