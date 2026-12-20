package usecase

import (
	"bytes"
	"context"
	"io"
	"log"
	"os"
	"strings"
	"testing"
	"time"
)

// recordingStrategy registra os parâmetros de política recebidos do caso de uso.
type recordingStrategy struct {
	key   string
	limit int
}

// Allow registra a chave e o limite e permite a requisição.
func (s *recordingStrategy) Allow(_ context.Context, key string, limit int, _, _ time.Duration) (bool, error) {
	s.key = key
	s.limit = limit
	return true, nil
}

// TestExecutePrefersConfiguredToken verifica se a política do token prevalece sobre a do IP.
func TestExecutePrefersConfiguredToken(t *testing.T) {
	strategy := &recordingStrategy{}
	var output bytes.Buffer
	logger := log.New(io.MultiWriter(os.Stdout, &output), "", 0)
	limiter, err := NewAllowRequest(strategy, 10, map[string]int{"premium": 100}, time.Minute, logger)
	if err != nil {
		t.Fatal(err)
	}

	allowed, err := limiter.Execute(context.Background(), "192.0.2.1", "premium")
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("configured token request should be allowed")
	}
	if strategy.key != "token:premium" || strategy.limit != 100 {
		t.Fatalf("got key %q with limit %d, want token:premium with limit 100", strategy.key, strategy.limit)
	}
	if !strings.Contains(output.String(), "rate limit policy selected: source=token, limit=100") {
		t.Fatalf("missing token policy log: %q", output.String())
	}
	if !strings.Contains(output.String(), "rate limit decision: source=token, allowed=true") {
		t.Fatalf("missing token decision log: %q", output.String())
	}
}

// TestExecuteUsesIPForUnconfiguredToken verifica se tokens desconhecidos usam a política de IP.
func TestExecuteUsesIPForUnconfiguredToken(t *testing.T) {
	strategy := &recordingStrategy{}
	var output bytes.Buffer
	logger := log.New(io.MultiWriter(os.Stdout, &output), "", 0)
	limiter, err := NewAllowRequest(strategy, 10, map[string]int{"premium": 100}, time.Minute, logger)
	if err != nil {
		t.Fatal(err)
	}

	_, err = limiter.Execute(context.Background(), "192.0.2.1", "unknown")
	if err != nil {
		t.Fatal(err)
	}
	if strategy.key != "ip:192.0.2.1" || strategy.limit != 10 {
		t.Fatalf("got key %q with limit %d, want IP key with limit 10", strategy.key, strategy.limit)
	}
	if !strings.Contains(output.String(), "rate limit policy selected: source=ip, limit=10") {
		t.Fatalf("missing IP policy log: %q", output.String())
	}
}
