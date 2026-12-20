package redis

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// TestLimiterStrategyCountsAndBlocks verifica a contagem, o bloqueio e a expiração das requisições.
func TestLimiterStrategyCountsAndBlocks(t *testing.T) {
	client := redis.NewClient(&redis.Options{
		Addr:     envOrDefault("REDIS_ADDR", "localhost:6379"),
		Password: os.Getenv("REDIS_PASSWORD"),
	})
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close Redis client: %v", err)
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("Redis unavailable; skipping strategy integration test: %v", err)
	}

	var output bytes.Buffer
	logger := log.New(io.MultiWriter(os.Stdout, &output), "", 0)
	strategy, err := NewLimiterStrategy(client, logger)
	if err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("strategy-test:%d", time.Now().UnixNano())
	window := 30 * time.Millisecond
	blockDuration := 80 * time.Millisecond

	allowed, err := strategy.Allow(context.Background(), key, 1, window, blockDuration)
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("first request should be allowed")
	}

	for attempt := 0; attempt < 2; attempt++ {
		allowed, err = strategy.Allow(context.Background(), key, 1, window, blockDuration)
		if err != nil {
			t.Fatal(err)
		}
		if allowed {
			t.Fatal("request above the limit should be blocked")
		}
	}

	time.Sleep(blockDuration + 30*time.Millisecond)
	allowed, err = strategy.Allow(context.Background(), key, 1, window, blockDuration)
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("request should be allowed after window and block expiry")
	}

	logs := output.String()
	for _, expected := range []string{
		"Redis counter created and window expiry set:",
		"Redis request allowed:",
		"Redis block applied:",
		"active block exists",
	} {
		if !strings.Contains(logs, expected) {
			t.Errorf("missing Redis action log %q in %q", expected, logs)
		}
	}
}

// envOrDefault retorna o valor da variável de ambiente ou um padrão para os testes de integração.
func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
