package middleware

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"os"
)

func init() {
	hostname, err := os.Hostname()
	if err != nil || hostname == "" {
		hostname = "localhost"
	}

	prefix = hostname
}

var prefix string

const RequestIDHeader = "X-Request-ID"

// Unexported key type prevents collisions with other packages' context values.
type requestIDKey struct{}

// RequestID attaches a unique ID to each request's context and response.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		port := r.URL.Port()
		id := rand.Text()
		id = fmt.Sprintf("%s:%s/%s", prefix, port, id)

		w.Header().Set(RequestIDHeader, id)
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetRequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
