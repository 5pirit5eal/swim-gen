// Package proxy forwards API requests to the backend service.
package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// MaxJSONBytes is the largest JSON request body the BFF accepts (2 MB).
	MaxJSONBytes int64 = 2 << 20
	// MaxMultipartBytes is the largest upload the BFF accepts (20 MB).
	MaxMultipartBytes int64 = 20 << 20

	// DefaultTimeout matches the Cloud Run request timeout: plan generation is
	// allowed to run long, but not unbounded.
	DefaultTimeout = 10 * time.Minute

	// apiPrefix is the prefix the frontend uses; it is stripped before forwarding.
	apiPrefix = "/api"
)

var forwardedResponseHeaders = []string{"Content-Type", "Content-Disposition", "Etag", "Vary"}

// BackendAuth builds the outbound authentication headers for a backend request.
type BackendAuth interface {
	Headers(ctx context.Context, userAuthorization string) (map[string]string, error)
}

// Handler proxies every /api request to the backend.
type Handler struct {
	// Target is the backend base URL.
	Target *url.URL
	// Client performs the backend request.
	Client *http.Client
	// Auth adds the service-to-service and user credentials.
	Auth BackendAuth
	// Logger receives proxy diagnostics.
	Logger *slog.Logger
	// Timeout bounds a backend call; it defaults to DefaultTimeout.
	Timeout time.Duration
}

// ServeHTTP forwards the request and relays the backend response.
//
// JSON bodies are read up to MaxJSONBytes and forwarded as they arrived; uploads
// are streamed up to MaxMultipartBytes with their original Content-Type so the
// multipart boundary survives. Backend responses are relayed with their status,
// body and the media related headers, and are never cached.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	target := *h.Target
	target.Path = strings.TrimSuffix(h.Target.Path, "/") + backendPath(r.URL.Path)
	target.RawQuery = r.URL.RawQuery

	contentType := r.Header.Get("Content-Type")
	multipart := strings.HasPrefix(contentType, "multipart/")
	h.logger().Debug(
		"Proxying request",
		"method", r.Method,
		"url", r.URL.RequestURI(),
		"target", target.String(),
		"multipart", multipart,
	)

	headers, err := h.authHeaders(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Error proxying request to backend")
		return
	}

	body, err := h.requestBody(w, r, multipart)
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "Request body too large")
		return
	}

	// The backend call is detached from the browser connection: an abandoned
	// request (SPA timeout, closed tab) must not abort work that is persisted
	// server-side. Context values, and with them the trace context, are kept.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), h.timeout())
	defer cancel()

	outbound, err := http.NewRequestWithContext(ctx, r.Method, target.String(), body)
	if err != nil {
		h.logger().Error("Failed to build backend request", "error", err)
		writeError(w, http.StatusInternalServerError, "Error proxying request to backend")
		return
	}
	for name, value := range headers {
		outbound.Header.Set(name, value)
	}
	if multipart {
		outbound.Header.Set("Content-Type", contentType)
		if r.ContentLength >= 0 {
			outbound.ContentLength = r.ContentLength
		}
	} else {
		outbound.Header.Set("Content-Type", jsonContentType(contentType))
	}

	response, err := h.client().Do(outbound)
	if err != nil {
		// A body limit that tripped while streaming an unknown-length upload
		// surfaces here, not during the size check above.
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "Request body too large")
			return
		}
		h.logger().Error("Error proxying request to "+target.String(), "error", err)
		writeError(w, http.StatusInternalServerError, "Error proxying request to backend")
		return
	}
	defer func() { _ = response.Body.Close() }()

	for _, name := range forwardedResponseHeaders {
		if value := response.Header.Get(name); value != "" {
			w.Header().Set(name, value)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(response.StatusCode)

	if _, err := io.Copy(w, response.Body); err != nil {
		h.logger().Error("Failed to relay backend response", "error", err)
		// Abort instead of completing a truncated response: the status is already
		// committed, so returning normally would let the client accept a partial
		// body as success.
		panic(http.ErrAbortHandler)
	}
}

// requestBody returns the body to send upstream, rejecting oversized payloads.
func (h *Handler) requestBody(w http.ResponseWriter, r *http.Request, multipart bool) (io.Reader, error) {
	if r.Body == nil {
		return http.NoBody, nil
	}

	limit := MaxJSONBytes
	if multipart {
		limit = MaxMultipartBytes
	}
	if r.ContentLength > limit {
		return http.NoBody, errors.New("request body too large")
	}

	// MaxBytesReader keeps the connection usage bounded even when the client lies
	// about Content-Length; the proxy streams uploads instead of buffering them.
	return http.MaxBytesReader(w, r.Body, limit), nil
}

// authHeaders builds the credentials for the backend, if an authenticator is set.
func (h *Handler) authHeaders(r *http.Request) (map[string]string, error) {
	if h.Auth == nil {
		return nil, nil
	}
	headers, err := h.Auth.Headers(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		h.logger().Error("Failed to authenticate with backend service", "error", err)
		return nil, err
	}
	return headers, nil
}

func (h *Handler) logger() *slog.Logger {
	if h.Logger == nil {
		return slog.Default()
	}
	return h.Logger
}

func (h *Handler) timeout() time.Duration {
	if h.Timeout <= 0 {
		return DefaultTimeout
	}
	return h.Timeout
}

func (h *Handler) client() *http.Client {
	if h.Client == nil {
		return http.DefaultClient
	}
	return h.Client
}

func backendPath(path string) string {
	trimmed := strings.TrimPrefix(path, apiPrefix)
	if trimmed == "" {
		return "/"
	}
	return trimmed
}

func jsonContentType(contentType string) string {
	if strings.HasPrefix(contentType, "application/json") {
		return contentType
	}
	return "application/json"
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": message})
}
