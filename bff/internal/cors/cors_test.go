package cors

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNormalizeOrigin(t *testing.T) {
	tests := map[string]string{
		"swim-gen.com":             "https://swim-gen.com",
		"app.swim-gen.com":         "https://app.swim-gen.com",
		"http://localhost:5173":    "http://localhost:5173",
		"https://swim-gen.com":     "https://swim-gen.com",
		"https://swim-gen.com/":    "https://swim-gen.com",
		"http://localhost:5173///": "http://localhost:5173",
		"swim-gen.com/":            "https://swim-gen.com",
		"https://SWIM-GEN.COM":     "https://swim-gen.com",
		"HTTP://LOCALHOST:5173":    "http://localhost:5173",
		"http://localhost:8080":    "http://localhost:8080",
		"https://example.com:8443": "https://example.com:8443",
		"https://example.com:443":  "https://example.com",
		"http://example.com:80":    "http://example.com",
		"http://example.com:443":   "http://example.com:443",
		"https://example.com:80":   "https://example.com:80",
		"HTTPS://EXAMPLE.COM:443":  "https://example.com",
		"*":                        "*",
		"":                         "",
	}

	for origin, want := range tests {
		if got := NormalizeOrigin(origin); got != want {
			t.Errorf("NormalizeOrigin(%q) = %q, want %q", origin, got, want)
		}
	}
}

func TestParseOrigins(t *testing.T) {
	if got := ParseOrigins(""); len(got) != 0 {
		t.Fatalf("ParseOrigins(\"\") = %v, want empty", got)
	}
	if got := ParseOrigins("   "); len(got) != 0 {
		t.Fatalf("ParseOrigins(whitespace) = %v, want empty", got)
	}

	got := ParseOrigins(" https://swim-gen.com , http://localhost:5173 , http://frontend:8080/ ")
	want := []string{"https://swim-gen.com", "http://localhost:5173", "http://frontend:8080"}
	if len(got) != len(want) {
		t.Fatalf("ParseOrigins() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ParseOrigins() = %v, want %v", got, want)
		}
	}
}

func TestIsOriginAllowed(t *testing.T) {
	allowed := []string{"https://swim-gen.com", "http://localhost:5173"}

	allowedOrigins := []string{
		"", "https://swim-gen.com", "http://localhost:5173",
		"https://swim-gen.com/", "HTTPS://SWIM-GEN.COM",
	}
	for _, origin := range allowedOrigins {
		if !IsOriginAllowed(origin, allowed) {
			t.Errorf("IsOriginAllowed(%q) = false, want true", origin)
		}
	}

	rejectedOrigins := []string{
		"https://malicious.com",
		"http://evil-swim-gen.com",
		"https://swim-gen.com.attacker.com",
		"https://not-swim-gen.com",
		"http://swim-gen.com",
		"https://localhost:5173",
		"https://swim-gen.com:8080",
		"http://localhost:3000",
		"null",
	}
	for _, origin := range rejectedOrigins {
		if IsOriginAllowed(origin, allowed) {
			t.Errorf("IsOriginAllowed(%q) = true, want false", origin)
		}
	}

	if !IsOriginAllowed("https://any.example", []string{"*"}) {
		t.Error("wildcard origin list must allow every origin")
	}
	if !IsOriginAllowed("null", []string{"null"}) {
		t.Error("explicitly allowed null origin must pass")
	}
}

func TestMiddlewarePreflight(t *testing.T) {
	handler := Middleware(Options{AllowedOrigins: []string{"https://swim-gen.com"}}, http.NotFoundHandler())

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
	if got := recorder.Header().Get("Access-Control-Allow-Methods"); got != "GET,POST,PUT,DELETE,OPTIONS" {
		t.Errorf("Access-Control-Allow-Methods = %q", got)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Headers"); got != "Content-Type,Authorization" {
		t.Errorf("Access-Control-Allow-Headers = %q", got)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want empty", got)
	}
}

func TestMiddlewareDoesNotEmitHeadersForUntrustedOrigins(t *testing.T) {
	handler := Middleware(Options{AllowedOrigins: []string{"https://swim-gen.com"}}, http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("OK")) },
	))

	for _, origin := range []string{"https://attacker.com", "null", "https://swim-gen.com.evil.com"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/health", nil)
		request.Header.Set("Origin", origin)
		handler.ServeHTTP(recorder, request)

		if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("origin %q got Access-Control-Allow-Origin %q, want none", origin, got)
		}
		if recorder.Code != http.StatusOK {
			t.Errorf("origin %q status = %d, want 200", origin, recorder.Code)
		}
	}
}

func TestMiddlewareEchoesAllowedOriginOnActualRequests(t *testing.T) {
	handler := Middleware(Options{AllowedOrigins: []string{"https://swim-gen.com", "http://localhost:5173"}}, http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("OK")) },
	))

	for _, origin := range []string{"https://swim-gen.com", "http://localhost:5173"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/health", nil)
		request.Header.Set("Origin", origin)
		handler.ServeHTTP(recorder, request)

		if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != origin {
			t.Errorf("origin %q got Access-Control-Allow-Origin %q", origin, got)
		}
	}
}

func TestMiddlewareAllowsRequestsWithoutOrigin(t *testing.T) {
	handler := Middleware(Options{AllowedOrigins: []string{"https://swim-gen.com"}}, http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("OK")) },
	))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))

	if recorder.Code != http.StatusOK || recorder.Body.String() != "OK" {
		t.Fatalf("status = %d body = %q, want 200 OK", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want none", got)
	}
}
