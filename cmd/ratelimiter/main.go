package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/denispolastri/rateLimiter/configs"
	redisstrategy "github.com/denispolastri/rateLimiter/internal/infra/redis"
	"github.com/denispolastri/rateLimiter/internal/infra/web"
	"github.com/denispolastri/rateLimiter/internal/usecase"
	"github.com/redis/go-redis/v9"
)

// main carrega a configuração, conecta ao Redis e inicia o servidor HTTP.
func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)
	cfg, err := configs.Load()
	if err != nil {
		logger.Fatalf("load configuration: %v", err)
	}

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddress,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDatabase,
	})
	defer func() {
		if err := client.Close(); err != nil {
			logger.Printf("close Redis client: %v", err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := client.Ping(ctx).Err(); err != nil {
		cancel()
		logger.Fatalf("connect to Redis: %v", err)
	}
	cancel()

	strategy, err := redisstrategy.NewLimiterStrategy(client)
	if err != nil {
		logger.Fatalf("create Redis strategy: %v", err)
	}
	limiter, err := usecase.NewAllowRequest(strategy, cfg.IPLimit, cfg.TokenLimits, cfg.BlockDuration)
	if err != nil {
		logger.Fatalf("create rate limiter: %v", err)
	}

	middleware := web.NewRateLimitMiddleware(limiter, logger)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := io.WriteString(w, "OK\n"); err != nil {
			logger.Printf("write HTTP response: %v", err)
		}
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           middleware.Wrap(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Printf("HTTP server listening on %s", cfg.HTTPAddress)
		serverErrors <- server.ListenAndServe()
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Fatalf("HTTP server failed: %v", err)
		}
	case <-signals:
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Printf("shut down HTTP server: %v", err)
		}
	}
}
