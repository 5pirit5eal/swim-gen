// Package auth identifies the calling user and authenticates the BFF to the
// backend service.
package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"golang.org/x/oauth2"
	"google.golang.org/api/idtoken"
)

// ErrBackendAuthentication is returned when no Google Identity token could be
// obtained for the backend service.
var ErrBackendAuthentication = errors.New("failed to authenticate with backend service")

const (
	// ServerlessAuthorizationHeader carries the Google Identity token. It stays
	// separate from the caller's Supabase token in the Authorization header.
	ServerlessAuthorizationHeader = "X-Serverless-Authorization"

	environmentDevelopment = "development"
)

// SubjectFromRequest returns the "sub" claim of the bearer token.
//
// The token is only decoded, never verified: the backend is the component that
// validates the Supabase JWT. The subject is used for rate limiting and log
// correlation only.
func SubjectFromRequest(r *http.Request) string {
	authorization := r.Header.Get("Authorization")
	if !strings.HasPrefix(authorization, "Bearer ") {
		return ""
	}

	parts := strings.Split(strings.TrimPrefix(authorization, "Bearer "), ".")
	if len(parts) < 2 {
		return ""
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}

	var claims struct {
		Subject string `json:"sub"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return ""
	}
	return claims.Subject
}

// TokenFetcher mints a Google-signed ID token for the given audience.
type TokenFetcher interface {
	IDToken(ctx context.Context, audience string) (string, error)
}

// GoogleTokenFetcher mints ID tokens from Application Default Credentials.
type GoogleTokenFetcher struct {
	mu      sync.Mutex
	sources map[string]oauth2.TokenSource
}

// IDToken returns a cached ID token for the audience, minting a new one when the
// token source reports that it expired.
func (f *GoogleTokenFetcher) IDToken(ctx context.Context, audience string) (string, error) {
	source, err := f.tokenSource(ctx, audience)
	if err != nil {
		return "", err
	}

	token, err := source.Token()
	if err != nil {
		return "", err
	}
	return token.AccessToken, nil
}

func (f *GoogleTokenFetcher) tokenSource(ctx context.Context, audience string) (oauth2.TokenSource, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if source, ok := f.sources[audience]; ok {
		return source, nil
	}

	source, err := idtoken.NewTokenSource(ctx, audience)
	if err != nil {
		return nil, err
	}
	if f.sources == nil {
		f.sources = make(map[string]oauth2.TokenSource, 1)
	}
	f.sources[audience] = source
	return source, nil
}

// HeaderBuilder builds the outbound authentication headers for a backend request.
type HeaderBuilder struct {
	// BackendURL is the audience of the Google Identity token.
	BackendURL string
	// Environment skips service-to-service authentication when set to development.
	Environment string
	// Fetcher mints the ID token; it is not used in development.
	Fetcher TokenFetcher
	// Logger receives the authentication diagnostics.
	Logger *slog.Logger
}

// Headers returns the headers for a backend request: the caller's own
// Authorization header is passed through, and the Google Identity token is added
// for the Cloud Run service-to-service hop.
func (b *HeaderBuilder) Headers(ctx context.Context, userAuthorization string) (map[string]string, error) {
	headers := make(map[string]string, 2)
	if userAuthorization != "" {
		headers["Authorization"] = userAuthorization
	}

	if b.BackendURL == "" || b.Environment == environmentDevelopment {
		b.logger().Debug("Skipping Google Identity auth for local development")
		return headers, nil
	}

	b.logger().Debug("Fetching Google Identity token for backend", "backend", b.BackendURL)
	token, err := b.Fetcher.IDToken(ctx, b.BackendURL)
	if err != nil {
		b.logger().Error("Failed to get Google Identity token: " + err.Error())
		return nil, ErrBackendAuthentication
	}

	headers[ServerlessAuthorizationHeader] = "Bearer " + token
	return headers, nil
}

func (b *HeaderBuilder) logger() *slog.Logger {
	if b.Logger == nil {
		return slog.Default()
	}
	return b.Logger
}
