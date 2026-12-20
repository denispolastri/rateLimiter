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
	if logger == nil {
		logger = log.Default()
	}
	return &RateLimitMiddleware{limiter: limiter, logger: logger}
}

// Wrap rejeita requisições bloqueadas e encaminha as permitidas ao próximo manipulador.
func (m *RateLimitMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		token := strings.TrimSpace(r.Header.Get("API_KEY"))
		m.logger.Printf("HTTP request received: method=%s, path=%s, client_ip=%s", r.Method, r.URL.Path, ip)
		allowed, err := m.limiter.Execute(r.Context(), ip, token)
		if err != nil {
			m.logger.Printf("HTTP request failed in rate limiter: method=%s, path=%s, error=%v", r.Method, r.URL.Path, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if !allowed {
			m.logger.Printf("HTTP request rejected: method=%s, path=%s, status=%d", r.Method, r.URL.Path, http.StatusTooManyRequests)
			w.WriteHeader(http.StatusTooManyRequests)
			if _, err := io.WriteString(w, blockedMessage); err != nil {
				m.logger.Printf("write rate limit response: %v", err)
			}
			return
		}

		m.logger.Printf("HTTP request allowed: method=%s, path=%s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
