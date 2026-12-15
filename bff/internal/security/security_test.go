package security

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHeadersSetsBaselineHeaders(t *testing.T) {
	recorder := httptest.NewRecorder()
	Headers(http.NotFoundHandler()).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))

	want := map[string]string{
		"X-Content-Type-Options":     "nosniff",
		"X-Frame-Options":            "SAMEORIGIN",
		"Referrer-Policy":            "strict-origin-when-cross-origin",
		"Permissions-Policy":         "camera=(), microphone=(), geolocation=(), payment=()",
		"Cross-Origin-Opener-Policy": "same-origin",
	}
	for name, value := range want {
		if got := recorder.Header().Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	if got := recorder.Header().Get("Strict-Transport-Security"); got != "" {
		t.Errorf("Strict-Transport-Security = %q on plain HTTP, want none", got)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "" {
		t.Errorf("Cache-Control = %q on non-API path, want none", got)
	}
}

func TestHeadersEmitsHSTSBehindTLS(t *testing.T) {
	for name, request := range map[string]*http.Request{
		"forwarded proto": func() *http.Request {
			r := httptest.NewRequest(http.MethodGet, "/health", nil)
			r.Header.Set("X-Forwarded-Proto", "https")
			return r
		}(),
		"terminated TLS": func() *http.Request {
			r := httptest.NewRequest(http.MethodGet, "/health", nil)
			r.TLS = &tls.ConnectionState{}
			return r
		}(),
	} {
		recorder := httptest.NewRecorder()
		Headers(http.NotFoundHandler()).ServeHTTP(recorder, request)
		if got := recorder.Header().Get("Strict-Transport-Security"); got != "max-age=31536000; includeSubDomains" {
			t.Errorf("%s: Strict-Transport-Security = %q", name, got)
		}
	}
}

func TestHeadersDisablesCachingForAPIResponses(t *testing.T) {
	recorder := httptest.NewRecorder()
	Headers(http.NotFoundHandler()).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/query", nil))

	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

func TestClientIP(t *testing.T) {
	tests := map[string]struct {
		forwardedFor string
		remoteAddr   string
		want         string
	}{
		"single hop":   {forwardedFor: "192.0.2.1", remoteAddr: "10.0.0.1:1234", want: "192.0.2.1"},
		"multi hop":    {forwardedFor: "198.51.100.1, 10.0.0.1, 10.0.0.2", remoteAddr: "10.0.0.1:1234", want: "198.51.100.1"},
		"padded entry": {forwardedFor: " 203.0.113.7 ", remoteAddr: "10.0.0.1:1234", want: "203.0.113.7"},
		"no header":    {remoteAddr: "203.0.113.9:4321", want: "203.0.113.9"},
		"unknown":      {want: "unknown"},
	}

	for name, test := range tests {
		request := httptest.NewRequest(http.MethodGet, "/api/test", nil)
		request.RemoteAddr = test.remoteAddr
		if test.forwardedFor != "" {
			request.Header.Set("X-Forwarded-For", test.forwardedFor)
		}

		if got := ClientIP(request); got != test.want {
			t.Errorf("%s: ClientIP() = %q, want %q", name, got, test.want)
		}
	}
}
