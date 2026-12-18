package web

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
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
	middleware := NewRateLimitMiddleware(staticLimiter{allowed: false}, log.New(io.Discard, "", 0))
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
}

// TestMiddlewareReturnsServerErrorWhenLimiterFails verifica se falhas do limitador retornam erro.
func TestMiddlewareReturnsServerErrorWhenLimiterFails(t *testing.T) {
	middleware := NewRateLimitMiddleware(staticLimiter{err: errors.New("Redis unavailable")}, log.New(io.Discard, "", 0))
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
}
