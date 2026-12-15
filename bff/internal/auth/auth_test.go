package auth

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSubjectFromRequest(t *testing.T) {
	request := func(authorization string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/api/query", nil)
		if authorization != "" {
			r.Header.Set("Authorization", authorization)
		}
		return r
	}

	token := "header." + base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"user-111"}`)) + ".signature"
	if got := SubjectFromRequest(request("Bearer " + token)); got != "user-111" {
		t.Errorf("SubjectFromRequest() = %q, want user-111", got)
	}

	for name, authorization := range map[string]string{
		"missing header":   "",
		"wrong scheme":     "Basic abc",
		"single segment":   "Bearer abc",
		"invalid base64":   "Bearer header.!!!.signature",
		"missing sub":      "Bearer header." + base64.RawURLEncoding.EncodeToString([]byte(`{"iss":"x"}`)) + ".signature",
		"payload not json": "Bearer header." + base64.RawURLEncoding.EncodeToString([]byte(`nope`)) + ".signature",
	} {
		if got := SubjectFromRequest(request(authorization)); got != "" {
			t.Errorf("%s: SubjectFromRequest() = %q, want empty", name, got)
		}
	}
}

// stubFetcher returns a fixed token or error.
type stubFetcher struct {
	token    string
	err      error
	audience string
}

func (f *stubFetcher) IDToken(_ context.Context, audience string) (string, error) {
	f.audience = audience
	if f.err != nil {
		return "", f.err
	}
	return f.token, nil
}

func TestHeadersPassesThroughUserAuthorizationInDevelopment(t *testing.T) {
	fetcher := &stubFetcher{token: "google-id-token"}
	builder := &HeaderBuilder{
		BackendURL:  "https://backend.example.com",
		Environment: "development",
		Fetcher:     fetcher,
		Logger:      slog.New(slog.DiscardHandler),
	}

	headers, err := builder.Headers(context.Background(), "Bearer test-token")
	if err != nil {
		t.Fatalf("Headers() error = %v", err)
	}
	if headers["Authorization"] != "Bearer test-token" {
		t.Errorf("Authorization = %q", headers["Authorization"])
	}
	if _, ok := headers[ServerlessAuthorizationHeader]; ok {
		t.Error("Google Identity token must be skipped in development")
	}
	if fetcher.audience != "" {
		t.Error("token fetcher was called in development")
	}
}

func TestHeadersAttachesGoogleIdentityToken(t *testing.T) {
	fetcher := &stubFetcher{token: "google-id-token"}
	builder := &HeaderBuilder{
		BackendURL: "https://backend.example.com",
		Fetcher:    fetcher,
		Logger:     slog.New(slog.DiscardHandler),
	}

	headers, err := builder.Headers(context.Background(), "Bearer user-token")
	if err != nil {
		t.Fatalf("Headers() error = %v", err)
	}
	if headers["Authorization"] != "Bearer user-token" {
		t.Errorf("Authorization = %q", headers["Authorization"])
	}
	if headers[ServerlessAuthorizationHeader] != "Bearer google-id-token" {
		t.Errorf("%s = %q", ServerlessAuthorizationHeader, headers[ServerlessAuthorizationHeader])
	}
	if fetcher.audience != "https://backend.example.com" {
		t.Errorf("audience = %q", fetcher.audience)
	}
}

func TestHeadersOmitsUserAuthorizationForAnonymousRequests(t *testing.T) {
	builder := &HeaderBuilder{
		BackendURL: "https://backend.example.com",
		Fetcher:    &stubFetcher{token: "google-id-token"},
		Logger:     slog.New(slog.DiscardHandler),
	}

	headers, err := builder.Headers(context.Background(), "")
	if err != nil {
		t.Fatalf("Headers() error = %v", err)
	}
	if _, ok := headers["Authorization"]; ok {
		t.Error("anonymous request must not carry an Authorization header")
	}
	if headers[ServerlessAuthorizationHeader] != "Bearer google-id-token" {
		t.Errorf("%s = %q", ServerlessAuthorizationHeader, headers[ServerlessAuthorizationHeader])
	}
}

func TestHeadersSkipsIdentityTokenWithoutBackendURL(t *testing.T) {
	fetcher := &stubFetcher{token: "google-id-token"}
	builder := &HeaderBuilder{Fetcher: fetcher, Logger: slog.New(slog.DiscardHandler)}

	headers, err := builder.Headers(context.Background(), "Bearer user-token")
	if err != nil {
		t.Fatalf("Headers() error = %v", err)
	}
	if _, ok := headers[ServerlessAuthorizationHeader]; ok {
		t.Error("no identity token expected without a backend URL")
	}
}

func TestHeadersFailsClosedWhenTokenFetchFails(t *testing.T) {
	var logs bytes.Buffer
	builder := &HeaderBuilder{
		BackendURL: "https://backend.example.com",
		Fetcher:    &stubFetcher{err: errors.New("Network timeout connecting to metadata server")},
		Logger:     slog.New(slog.NewTextHandler(&logs, nil)),
	}

	headers, err := builder.Headers(context.Background(), "")
	if !errors.Is(err, ErrBackendAuthentication) {
		t.Fatalf("Headers() error = %v, want ErrBackendAuthentication", err)
	}
	if headers != nil {
		t.Errorf("Headers() = %v, want nil", headers)
	}
	if !strings.Contains(logs.String(), "Failed to get Google Identity token: Network timeout connecting to metadata server") {
		t.Errorf("log output missing the sanitized failure message: %s", logs.String())
	}
}
