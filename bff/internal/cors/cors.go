// Package cors enforces strict origin matching for browser requests.
package cors

import (
	"net/http"
	"net/url"
	"strings"
)

// Default backend methods and headers advertised during a preflight request.
var (
	DefaultMethods        = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	DefaultAllowedHeaders = []string{"Content-Type", "Authorization"}
)

// Options configures the CORS middleware.
type Options struct {
	// AllowedOrigins are normalized origins; the literal "*" allows every origin.
	AllowedOrigins []string
	// Methods are advertised in Access-Control-Allow-Methods.
	Methods []string
	// AllowedHeaders are advertised in Access-Control-Allow-Headers.
	AllowedHeaders []string
}

// NormalizeOrigin canonicalizes an origin: it defaults the scheme to https,
// strips trailing slashes and lowercases scheme and host while keeping the port.
func NormalizeOrigin(origin string) string {
	trimmed := strings.TrimSpace(origin)
	if trimmed == "" || trimmed == "*" {
		return trimmed
	}

	withScheme := trimmed
	if !hasScheme(withScheme) {
		withScheme = "https://" + withScheme
	}

	parsed, err := url.Parse(withScheme)
	if err != nil || parsed.Host == "" {
		return strings.TrimRight(withScheme, "/")
	}

	scheme := strings.ToLower(parsed.Scheme)
	host := strings.ToLower(parsed.Hostname())
	port := parsed.Port()
	// Browsers omit the default port from the Origin header, so the configured
	// origin must omit it too or the exact match fails.
	if port == defaultPort(scheme) {
		port = ""
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port != "" {
		host += ":" + port
	}

	return scheme + "://" + host
}

func defaultPort(scheme string) string {
	switch scheme {
	case "http":
		return "80"
	case "https":
		return "443"
	default:
		return ""
	}
}

// ParseOrigins parses a comma separated origin list and normalizes every entry.
func ParseOrigins(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}

	origins := make([]string, 0, strings.Count(raw, ",")+1)
	for _, candidate := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(candidate); trimmed != "" {
			origins = append(origins, NormalizeOrigin(trimmed))
		}
	}
	return origins
}

// IsOriginAllowed reports whether the request origin matches the allowed list.
// Requests without an Origin header (server-to-server, health checks) are allowed;
// the literal "null" origin only passes when it was configured explicitly.
func IsOriginAllowed(origin string, allowed []string) bool {
	if origin == "" {
		return true
	}
	if origin == "null" {
		return contains(allowed, "null")
	}
	if contains(allowed, "*") {
		return true
	}
	return contains(allowed, NormalizeOrigin(origin))
}

// Middleware answers preflight requests and echoes the origin for allowed callers.
// Credentials are never enabled: the application authenticates with bearer tokens.
func Middleware(options Options, next http.Handler) http.Handler {
	methods := joined(options.Methods, DefaultMethods)
	allowedHeaders := joined(options.AllowedHeaders, DefaultAllowedHeaders)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if IsOriginAllowed(origin, options.AllowedOrigins) && origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}

		if r.Method != http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		if _, ok := w.Header()["Access-Control-Allow-Origin"]; ok {
			w.Header().Set("Access-Control-Allow-Methods", methods)
			if r.Header.Get("Access-Control-Request-Headers") != "" {
				w.Header().Set("Access-Control-Allow-Headers", allowedHeaders)
			}
		}
		w.Header().Set("Content-Length", "0")
		w.WriteHeader(http.StatusOK)
	})
}

func hasScheme(origin string) bool {
	lowered := strings.ToLower(origin)
	return strings.HasPrefix(lowered, "http://") || strings.HasPrefix(lowered, "https://")
}

func joined(values, fallback []string) string {
	if len(values) == 0 {
		values = fallback
	}
	return strings.Join(values, ",")
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
