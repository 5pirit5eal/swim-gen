package logging

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := map[string]slog.Level{
		"DEBUG":   slog.LevelDebug,
		"debug":   slog.LevelDebug,
		"INFO":    slog.LevelInfo,
		"WARN":    slog.LevelWarn,
		"WARNING": slog.LevelWarn,
		"ERROR":   slog.LevelError,
		"INVALID": slog.LevelInfo,
		"":        slog.LevelInfo,
	}

	for raw, want := range tests {
		if got := ParseLevel(raw); got != want {
			t.Errorf("ParseLevel(%q) = %v, want %v", raw, got, want)
		}
	}
}

func TestNewFiltersBelowConfiguredLevel(t *testing.T) {
	var output bytes.Buffer
	logger := New(&output, slog.LevelInfo, false)

	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warn message")
	logger.Error("error message")

	for _, want := range []string{"info message", "warn message", "error message"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("output is missing %q: %s", want, output.String())
		}
	}
	if strings.Contains(output.String(), "debug message") {
		t.Errorf("output contains a filtered debug message: %s", output.String())
	}
}

func TestNewWritesCloudLoggingFields(t *testing.T) {
	var output bytes.Buffer
	logger := New(&output, slog.LevelDebug, true)

	logger.Warn("blocked request", "user_id", "user-111")

	entry := map[string]any{}
	if err := json.Unmarshal(bytes.TrimSpace(output.Bytes()), &entry); err != nil {
		t.Fatalf("log entry is not JSON: %v (%s)", err, output.String())
	}
	if entry["severity"] != "WARNING" {
		t.Errorf("severity = %v, want WARNING", entry["severity"])
	}
	if entry["message"] != "blocked request" {
		t.Errorf("message = %v", entry["message"])
	}
	if _, ok := entry["timestamp"]; !ok {
		t.Errorf("timestamp field missing: %v", entry)
	}
	if entry["user_id"] != "user-111" {
		t.Errorf("user_id = %v", entry["user_id"])
	}
	if _, ok := entry["level"]; ok {
		t.Errorf("raw level field leaked into Cloud Logging entry: %v", entry)
	}
}

func TestRequestLoggerRecordsRequestFields(t *testing.T) {
	jwt := "header." + base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"user-111"}`)) + ".signature"

	tests := map[string]struct {
		path          string
		status        int
		authorization string
		wantLogged    bool
		wantUser      string
		wantSeverity  string
	}{
		"successful user request": {path: "/api/query", status: http.StatusOK, authorization: "Bearer " + jwt, wantLogged: true, wantUser: "user-111", wantSeverity: "INFO"},
		"client error":            {path: "/api/query", status: http.StatusBadRequest, authorization: "Bearer " + jwt, wantLogged: true, wantSeverity: "WARNING"},
		"server error":            {path: "/api/query", status: http.StatusInternalServerError, wantLogged: true, wantSeverity: "ERROR"},
		"health check":            {path: "/health", status: http.StatusOK, wantLogged: false},
	}

	for name, test := range tests {
		var output bytes.Buffer
		handler := RequestLogger(
			New(&output, slog.LevelDebug, true),
			"test-project",
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(test.status) }),
		)

		request := httptest.NewRequest(http.MethodPost, test.path, nil)
		if test.authorization != "" {
			request.Header.Set("Authorization", test.authorization)
		}
		handler.ServeHTTP(httptest.NewRecorder(), request)

		if !test.wantLogged {
			if output.Len() != 0 {
				t.Errorf("%s: unexpected log entry %s", name, output.String())
			}
			continue
		}

		entry := map[string]any{}
		if err := json.Unmarshal(bytes.TrimSpace(output.Bytes()), &entry); err != nil {
			t.Fatalf("%s: log entry is not JSON: %v (%s)", name, err, output.String())
		}
		if entry["severity"] != test.wantSeverity {
			t.Errorf("%s: severity = %v, want %s", name, entry["severity"], test.wantSeverity)
		}
		if entry["message"] != "POST "+test.path+" "+strconv.Itoa(test.status) {
			t.Errorf("%s: message = %v", name, entry["message"])
		}
		if user, ok := entry["user_id"]; ok {
			if test.wantUser == "" {
				t.Errorf("%s: user_id %v logged for a failed request", name, user)
			} else if user != test.wantUser {
				t.Errorf("%s: user_id = %v, want %s", name, user, test.wantUser)
			}
		} else if test.wantUser != "" {
			t.Errorf("%s: user_id missing", name)
		}
		if _, ok := entry["httpRequest"]; !ok {
			t.Errorf("%s: httpRequest group missing: %v", name, entry)
		}
		if _, ok := entry["httpResponse"]; !ok {
			t.Errorf("%s: httpResponse group missing: %v", name, entry)
		}
	}
}
