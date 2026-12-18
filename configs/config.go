package configs

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config reúne as configurações HTTP, de limite de requisições e do Redis.
type Config struct {
	HTTPAddress   string
	IPLimit       int
	TokenLimits   map[string]int
	BlockDuration time.Duration
	RedisAddress  string
	RedisPassword string
	RedisDatabase int
}

// Load lê as variáveis de ambiente e aplica os valores padrão documentados.
func Load() (Config, error) {
	ipLimit, err := envInt("RATE_LIMIT", 10)
	if err != nil {
		return Config{}, fmt.Errorf("RATE_LIMIT must be a positive integer: %w", err)
	}
	if ipLimit <= 0 {
		return Config{}, fmt.Errorf("RATE_LIMIT must be a positive integer")
	}

	blockDuration, err := envDuration("BLOCK_DURATION", 5*time.Minute)
	if err != nil {
		return Config{}, fmt.Errorf("BLOCK_DURATION must be a positive duration: %w", err)
	}
	if blockDuration <= 0 {
		return Config{}, fmt.Errorf("BLOCK_DURATION must be a positive duration")
	}

	redisDatabase, err := envInt("REDIS_DB", 0)
	if err != nil {
		return Config{}, fmt.Errorf("REDIS_DB must be a non-negative integer: %w", err)
	}
	if redisDatabase < 0 {
		return Config{}, fmt.Errorf("REDIS_DB must be a non-negative integer")
	}

	tokenLimits, err := parseTokenLimits(os.Getenv("TOKEN_LIMITS"))
	if err != nil {
		return Config{}, err
	}

	return Config{
		HTTPAddress:   envString("HTTP_ADDRESS", ":8080"),
		IPLimit:       ipLimit,
		TokenLimits:   tokenLimits,
		BlockDuration: blockDuration,
		RedisAddress:  envString("REDIS_ADDR", "localhost:6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDatabase: redisDatabase,
	}, nil
}

// envString retorna o valor da variável de ambiente ou o padrão, se estiver vazia.
func envString(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// envInt converte uma variável de ambiente em inteiro ou retorna o valor padrão.
func envInt(name string, fallback int) (int, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return parsed, nil
}

// envDuration converte uma variável de ambiente em time.Duration ou retorna o padrão.
func envDuration(name string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return parsed, nil
}

// parseTokenLimits lê entradas token=limite separadas por vírgula.
func parseTokenLimits(value string) (map[string]int, error) {
	limits := make(map[string]int)
	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		token, rawLimit, found := strings.Cut(entry, "=")
		if !found || strings.TrimSpace(token) == "" {
			return nil, fmt.Errorf("invalid TOKEN_LIMITS entry %q; expected token=limit", entry)
		}
		limit, err := strconv.Atoi(strings.TrimSpace(rawLimit))
		if err != nil || limit <= 0 {
			return nil, fmt.Errorf("TOKEN_LIMITS entry %q must have a positive integer limit", entry)
		}
		token = strings.TrimSpace(token)
		if _, exists := limits[token]; exists {
			return nil, fmt.Errorf("duplicate token in TOKEN_LIMITS: %q", token)
		}
		limits[token] = limit
	}
	return limits, nil
}
