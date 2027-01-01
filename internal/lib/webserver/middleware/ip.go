package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"
)

const IPExtractorKey = "ip"

func IPExtractor() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := extractIPDirect(r)

			// Any client can send the client IP headers, only a reverse proxy on the same host
			// or in the private network (e.g. another docker container) is trusted.
			if parsed := net.ParseIP(ip); parsed != nil && (parsed.IsLoopback() || parsed.IsPrivate()) {
				if forwarded := extractIPFromXFFHeader(r); forwarded != "" {
					ip = forwarded
				} else if realIP := extractIPFromRealIPHeader(r); realIP != "" {
					ip = realIP
				}
			}

			r = r.WithContext(context.WithValue(r.Context(), IPExtractorKey, ip))

			next.ServeHTTP(w, r)
		})
	}
}

func extractIPDirect(r *http.Request) string {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}

func extractIPFromXFFHeader(r *http.Request) string {
	// The proxy appends the address it sees, everything before it can be sent by the client.
	xff := strings.Join(r.Header.Values("X-Forwarded-For"), ",")
	ip := strings.TrimSpace(xff[strings.LastIndex(xff, ",")+1:])
	if net.ParseIP(ip) != nil {
		return ip
	}
	return ""
}

func extractIPFromRealIPHeader(r *http.Request) string {
	if xrip := r.Header.Get("X-Real-IP"); xrip != "" {
		ip := strings.TrimSpace(xrip)
		if net.ParseIP(ip) != nil {
			return ip
		}
	}
	return ""
}
