package web

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// staticLimiter retorna uma decisão configurada para cada requisição de teste.
type staticLimiter struct {
	allowed bool
	err     error
}

// Execute retorna a decisão configurada no limitador simulado.
func (l staticLimiter) Execute(context.Context, string, string) (bool, error) {
	return l.allowed, l.err
}

// TestMiddlewareReturnsExact429 verifica se requisições bloqueadas recebem a resposta exigida.
func TestMiddlewareReturnsExact429(t *testing.T) {
	var output bytes.Buffer
	logger := log.New(io.MultiWriter(os.Stdout, &output), "", 0)
	middleware := NewRateLimitMiddleware(staticLimiter{allowed: false}, logger)
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("blocked request reached the next handler")
	})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	middleware.Wrap(next).ServeHTTP(response, request)

	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("got status %d, want 429", response.Code)
	}
	if got := response.Body.String(); got != blockedMessage {
		t.Fatalf("got body %q, want exact message %q", got, blockedMessage)
	}
	if !strings.Contains(output.String(), "HTTP request rejected: method=GET, path=/, status=429") {
		t.Fatalf("missing rejection log: %q", output.String())
	}
}

// TestMiddlewareReturnsServerErrorWhenLimiterFails verifica se falhas do limitador retornam erro.
func TestMiddlewareReturnsServerErrorWhenLimiterFails(t *testing.T) {
	var output bytes.Buffer
	logger := log.New(io.MultiWriter(os.Stdout, &output), "", 0)
	middleware := NewRateLimitMiddleware(staticLimiter{err: errors.New("Redis unavailable")}, logger)
	response := httptest.NewRecorder()
	middleware.Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("failed limiter request reached the next handler")
	})).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want 500", response.Code)
	}
	if !strings.HasPrefix(response.Body.String(), "internal server error") {
		t.Fatalf("unexpected error body: %q", response.Body.String())
	}
	if !strings.Contains(output.String(), "HTTP request failed in rate limiter:") {
		t.Fatalf("missing failure log: %q", output.String())
	}
}

func TestMiddlewareLogsAllowedRequest(t *testing.T) {
	var output bytes.Buffer
	logger := log.New(io.MultiWriter(os.Stdout, &output), "", 0)
	middleware := NewRateLimitMiddleware(staticLimiter{allowed: true}, logger)
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})
	response := httptest.NewRecorder()

	middleware.Wrap(next).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if !called || response.Code != http.StatusNoContent {
		t.Fatalf("allowed request did not reach next handler: called=%t, status=%d", called, response.Code)
	}
	if !strings.Contains(output.String(), "HTTP request allowed: method=GET, path=/") {
		t.Fatalf("missing allow log: %q", output.String())
	}
}
