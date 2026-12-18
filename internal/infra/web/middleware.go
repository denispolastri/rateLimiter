package web

import (
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
)

const blockedMessage = "you have reached the maximum number of requests or actions allowed within a certain time frame"

// RequestLimiter define a operação de negócio necessária ao middleware HTTP.
type RequestLimiter interface {
	Execute(ctx context.Context, ip, token string) (bool, error)
}

// RateLimitMiddleware verifica uma requisição antes de encaminhá-la ao próximo manipulador.
type RateLimitMiddleware struct {
	limiter RequestLimiter
	logger  *log.Logger
}

// NewRateLimitMiddleware cria o adaptador HTTP para o caso de uso do limitador.
func NewRateLimitMiddleware(limiter RequestLimiter, logger *log.Logger) *RateLimitMiddleware {
	return &RateLimitMiddleware{limiter: limiter, logger: logger}
}

// Wrap rejeita requisições bloqueadas e encaminha as permitidas ao próximo manipulador.
func (m *RateLimitMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		allowed, err := m.limiter.Execute(r.Context(), ip, strings.TrimSpace(r.Header.Get("API_KEY")))
		if err != nil {
			m.logger.Printf("rate limiter failed: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if !allowed {
			w.WriteHeader(http.StatusTooManyRequests)
			if _, err := io.WriteString(w, blockedMessage); err != nil {
				m.logger.Printf("write rate limit response: %v", err)
			}
			return
		}

		next.ServeHTTP(w, r)
	})
}
