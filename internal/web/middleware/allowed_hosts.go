package middleware

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

const (
	key = ""
)

// AllowedHostsMiddleware validates that the request's Host header
// matches one of the allowed hostnames from the configuration.
// This helps prevent Host header attacks.
func AllowedHostsMiddleware(allowedHosts []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract hostname from Host header (without port)
		host := r.Host
		if idx := strings.LastIndex(host, ":"); idx != -1 {
			// Check if it's not an IPv6 address in brackets
			if !strings.HasPrefix(host, "[") {
				host = host[:idx]
			}
		}

		// Check if the host is in the allowed list
		allowed := slices.Contains(allowedHosts, host)

		if !allowed {
			http.Error(w, fmt.Sprintf("Forbidden: invalid host '%s'", host), http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func AllowedHosts(context.Context) ([]string, error) {
	hosts := []string{}
	return hosts, nil
}
