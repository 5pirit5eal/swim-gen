package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/5pirit5eal/swim-gen/bff/internal/config"
	"github.com/5pirit5eal/swim-gen/bff/internal/ratelimit"
)

// stubAuth adds the service token without contacting Google.
type stubAuth struct {
	user string
}

func (a *stubAuth) Headers(_ context.Context, userAuthorization string) (map[string]string, error) {
	a.user = userAuthorization
	return map[string]string{"X-Serverless-Authorization": "Bearer google-identity-token"}, nil
}

func testConfig(backendURL string) config.Config {
	return config.Config{
		BackendURL:  backendURL,
		FrontendURL: "https://swim-gen.com",
		ServiceName: "swim-gen-bff-test",
		Environment: "test",
	}
}

// newTestHandler builds the production middleware chain around a stub backend.
func newTestHandler(t *testing.T, backendURL string) (http.Handler, *stubAuth) {
	t.Helper()

	authenticator := &stubAuth{}
	handler, err := newHandler(handlerOptions{
		config:      testConfig(backendURL),
		logger:      slog.New(slog.DiscardHandler),
		backendAuth: authenticator,
	})
	if err != nil {
		t.Fatalf("newHandler() error = %v", err)
	}
	return handler, authenticator
}

func TestHealthEndpoint(t *testing.T) {
	backend := httptest.NewServer(http.NotFoundHandler())
	defer backend.Close()

	handler, _ := newTestHandler(t, backend.URL)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := recorder.Body.String(); got != "OK" {
		t.Errorf("body = %q, want OK", got)
	}
	if got := recorder.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
	if got := recorder.Header().Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
		t.Errorf("Referrer-Policy = %q", got)
	}
	if got := recorder.Header().Get("Permissions-Policy"); got != "camera=(), microphone=(), geolocation=(), payment=()" {
		t.Errorf("Permissions-Policy = %q", got)
	}
}

func TestCORSPreflightOnHealth(t *testing.T) {
	backend := httptest.NewServer(http.NotFoundHandler())
	defer backend.Close()

	handler, _ := newTestHandler(t, backend.URL)
	request := httptest.NewRequest(http.MethodOptions, "/health", nil)
	request.Header.Set("Origin", "https://swim-gen.com")
	request.Header.Set("Access-Control-Request-Method", "POST")
	request.Header.Set("Access-Control-Request-Headers", "Content-Type,Authorization")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "https://swim-gen.com" {
		t.Errorf("Access-Control-Allow-Origin = %q", got)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want empty", got)
	}
}

func TestProxyIntegration(t *testing.T) {
	var received *http.Request
	var body []byte
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = r
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer backend.Close()

	handler, authenticator := newTestHandler(t, backend.URL)
	request := httptest.NewRequest(http.MethodPost, "/api/query", strings.NewReader(`{"query":"test"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer user-supabase-token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", recorder.Code)
	}
	if got := recorder.Body.String(); got != `{"success":true}` {
		t.Errorf("body = %q", got)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if received == nil {
		t.Fatal("backend did not receive the request")
	}
	if received.URL.Path != "/query" {
		t.Errorf("backend path = %q, want /query", received.URL.Path)
	}
	if got := received.Header.Get("X-Serverless-Authorization"); got != "Bearer google-identity-token" {
		t.Errorf("backend X-Serverless-Authorization = %q", got)
	}
	if authenticator.user != "Bearer user-supabase-token" {
		t.Errorf("passthrough user authorization = %q", authenticator.user)
	}
	if string(body) != `{"query":"test"}` {
		t.Errorf("backend body = %q", body)
	}
}

func TestRateLimitIsolatesAuthenticatedUsers(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer backend.Close()

	handler, _ := newTestHandler(t, backend.URL)
	userOne := bearerToken("user-111")
	userTwo := bearerToken("user-222")

	send := func(authorization string) int {
		request := httptest.NewRequest(http.MethodGet, "/api/user-test", nil)
		request.Header.Set("Authorization", authorization)
		request.Header.Set("X-Forwarded-For", "203.0.113.50")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder.Code
	}

	for i := 0; i < ratelimit.Limit; i++ {
		if status := send(userOne); status != http.StatusOK {
			t.Fatalf("request %d from user 1 got %d, want 200", i+1, status)
		}
	}
	if status := send(userOne); status != http.StatusTooManyRequests {
		t.Fatalf("user 1 above the limit got %d, want 429", status)
	}
	if status := send(userTwo); status != http.StatusOK {
		t.Fatalf("user 2 sharing the IP got %d, want 200", status)
	}
}

func TestRateLimitUsesLeftmostForwardedFor(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	handler, _ := newTestHandler(t, backend.URL)

	send := func(forwardedFor string) int {
		request := httptest.NewRequest(http.MethodGet, "/api/test-hops", nil)
		request.Header.Set("X-Forwarded-For", forwardedFor)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder.Code
	}

	chain := "198.51.100.1, 10.0.0.1, 10.0.0.2"
	for i := 0; i < ratelimit.Limit; i++ {
		if status := send(chain); status != http.StatusOK {
			t.Fatalf("request %d got %d, want 200", i+1, status)
		}
	}
	if status := send(chain); status != http.StatusTooManyRequests {
		t.Fatalf("client above the limit got %d, want 429", status)
	}
	if status := send("198.51.100.2, 10.0.0.1, 10.0.0.2"); status != http.StatusOK {
		t.Fatalf("a different client through the same proxy chain got %d, want 200", status)
	}
}

func TestNewHandlerRejectsMissingBackendURL(t *testing.T) {
	_, err := newHandler(handlerOptions{config: testConfig("")})
	if err == nil {
		t.Fatal("newHandler() accepted an empty BACKEND_URL")
	}
}

func bearerToken(subject string) string {
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"sub":%q}`, subject)))
	return "Bearer header." + payload + ".signature"
}
