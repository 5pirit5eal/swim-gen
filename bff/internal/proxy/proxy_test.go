package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// recordingBackend captures the request it receives and replies with the configured response.
type recordingBackend struct {
	server       *httptest.Server
	method       string
	path         string
	query        string
	header       http.Header
	body         []byte
	status       int
	response     string
	replyHeaders map[string]string
}

func newRecordingBackend(t *testing.T) *recordingBackend {
	t.Helper()

	backend := &recordingBackend{status: http.StatusOK, response: `{"success":true}`}
	backend.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		backend.method = r.Method
		backend.path = r.URL.Path
		backend.query = r.URL.RawQuery
		backend.header = r.Header.Clone()
		backend.body, _ = io.ReadAll(r.Body)

		for name, value := range backend.replyHeaders {
			w.Header().Set(name, value)
		}
		w.WriteHeader(backend.status)
		_, _ = w.Write([]byte(backend.response))
	}))
	t.Cleanup(backend.server.Close)
	return backend
}

func (b *recordingBackend) url(t *testing.T) *url.URL {
	t.Helper()
	target, err := url.Parse(b.server.URL)
	if err != nil {
		t.Fatalf("parsing backend URL: %v", err)
	}
	return target
}

type stubAuth struct {
	headers map[string]string
	err     error
	user    string
}

func (a *stubAuth) Headers(_ context.Context, userAuthorization string) (map[string]string, error) {
	a.user = userAuthorization
	return a.headers, a.err
}

func newHandlerFor(t *testing.T, backend *recordingBackend, auth BackendAuth) *Handler {
	t.Helper()
	return &Handler{
		Target: backend.url(t),
		Auth:   auth,
		Logger: slog.New(slog.DiscardHandler),
	}
}

func TestForwardsJSONRequestWithAuthHeaders(t *testing.T) {
	backend := newRecordingBackend(t)
	backend.replyHeaders = map[string]string{"Content-Type": "application/json", "Etag": `"abc"`}
	authenticator := &stubAuth{headers: map[string]string{
		"Authorization":              "Bearer user-supabase-token",
		"X-Serverless-Authorization": "Bearer google-identity-token",
	}}
	handler := newHandlerFor(t, backend, authenticator)

	request := httptest.NewRequest(http.MethodPost, "/api/query?limit=5", strings.NewReader(`{"query":"test"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer user-supabase-token")
	request.Header.Set("Cookie", "session=secret")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if backend.method != http.MethodPost {
		t.Errorf("backend method = %s, want POST", backend.method)
	}
	if backend.path != "/query" {
		t.Errorf("backend path = %s, want /query", backend.path)
	}
	if backend.query != "limit=5" {
		t.Errorf("backend query = %s, want limit=5", backend.query)
	}
	if got := string(backend.body); got != `{"query":"test"}` {
		t.Errorf("backend body = %s", got)
	}
	if got := backend.header.Get("Authorization"); got != "Bearer user-supabase-token" {
		t.Errorf("backend Authorization = %q", got)
	}
	if got := backend.header.Get("X-Serverless-Authorization"); got != "Bearer google-identity-token" {
		t.Errorf("backend X-Serverless-Authorization = %q", got)
	}
	if got := backend.header.Get("Cookie"); got != "" {
		t.Errorf("client cookie was forwarded to the backend: %q", got)
	}
	if got := backend.header.Get("Content-Type"); got != "application/json" {
		t.Errorf("backend Content-Type = %q", got)
	}

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("response Content-Type = %q", got)
	}
	if got := recorder.Header().Get("Etag"); got != `"abc"` {
		t.Errorf("response Etag = %q", got)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("response Cache-Control = %q, want no-store", got)
	}
	if got := recorder.Body.String(); got != `{"success":true}` {
		t.Errorf("response body = %q", got)
	}
}

func TestStreamsMultipartUploadWithBoundary(t *testing.T) {
	backend := newRecordingBackend(t)
	handler := newHandlerFor(t, backend, &stubAuth{})

	var payload bytes.Buffer
	writer := multipart.NewWriter(&payload)
	part, err := writer.CreateFormFile("file", "plan.png")
	if err != nil {
		t.Fatalf("creating form file: %v", err)
	}
	if _, err := part.Write([]byte("dummy-content")); err != nil {
		t.Fatalf("writing form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("closing multipart writer: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/file-to-plan", bytes.NewReader(payload.Bytes()))
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := backend.header.Get("Content-Type"); got != writer.FormDataContentType() {
		t.Errorf("backend Content-Type = %q, want %q", got, writer.FormDataContentType())
	}
	if got := backend.body; !bytes.Contains(got, []byte("dummy-content")) {
		t.Errorf("multipart body was not streamed through: %q", got)
	}
	if backend.header.Get("Content-Length") == "" {
		t.Error("multipart request lost its Content-Length")
	}
}

func TestRelaysBackendErrorResponse(t *testing.T) {
	backend := newRecordingBackend(t)
	backend.status = http.StatusBadRequest
	backend.response = "bad request plain text"
	backend.replyHeaders = map[string]string{"Content-Type": "text/plain; charset=utf-8"}
	handler := newHandlerFor(t, backend, &stubAuth{})

	request := httptest.NewRequest(http.MethodGet, "/api/text-error", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := recorder.Body.String(); got != "bad request plain text" {
		t.Errorf("body = %q", got)
	}
}

func TestRelaysSuccessfulTextResponse(t *testing.T) {
	backend := newRecordingBackend(t)
	backend.response = "plain text payload"
	backend.replyHeaders = map[string]string{"Content-Type": "text/plain; charset=utf-8"}
	handler := newHandlerFor(t, backend, &stubAuth{})

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/text-endpoint", nil))

	if recorder.Code != http.StatusOK || recorder.Body.String() != "plain text payload" {
		t.Fatalf("status = %d body = %q", recorder.Code, recorder.Body.String())
	}
}

func TestAnonymousRequestForwardsWithoutAuthorization(t *testing.T) {
	backend := newRecordingBackend(t)
	authenticator := &stubAuth{headers: map[string]string{"X-Serverless-Authorization": "Bearer google-identity-token"}}
	handler := newHandlerFor(t, backend, authenticator)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/public-endpoint", strings.NewReader(`{"data":"test"}`)))

	if authenticator.user != "" {
		t.Errorf("user authorization = %q, want empty", authenticator.user)
	}
	if got := backend.header.Get("X-Serverless-Authorization"); got != "Bearer google-identity-token" {
		t.Errorf("X-Serverless-Authorization = %q", got)
	}
	if got := backend.header.Get("Authorization"); got != "" {
		t.Errorf("anonymous request forwarded an Authorization header: %q", got)
	}
}

func TestReturnsServerErrorWhenBackendIsUnreachable(t *testing.T) {
	backend := newRecordingBackend(t)
	handler := newHandlerFor(t, backend, &stubAuth{})
	backend.server.Close()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/query", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}

	body := map[string]string{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("error body is not JSON: %v (%s)", err, recorder.Body.String())
	}
	if body["message"] != "Error proxying request to backend" {
		t.Errorf("message = %q", body["message"])
	}
}

func TestReturnsServerErrorWhenBackendAuthenticationFails(t *testing.T) {
	backend := newRecordingBackend(t)
	handler := newHandlerFor(t, backend, &stubAuth{err: errors.New("no credentials")})

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/query", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	if backend.method != "" {
		t.Error("request was forwarded although authentication failed")
	}
}

func TestRejectsOversizedJSONBody(t *testing.T) {
	backend := newRecordingBackend(t)
	handler := newHandlerFor(t, backend, &stubAuth{})

	oversized := bytes.Repeat([]byte("a"), int(MaxJSONBytes)+1)
	request := httptest.NewRequest(http.MethodPost, "/api/query", bytes.NewReader(oversized))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", recorder.Code)
	}
	if backend.method != "" {
		t.Error("oversized request was forwarded to the backend")
	}
}

func TestStripsOnlyTheAPIPrefix(t *testing.T) {
	tests := map[string]string{
		"/api/query":        "/query",
		"/api/api/query":    "/api/query",
		"/api":              "/",
		"/api/file-to-plan": "/file-to-plan",
	}

	for path, want := range tests {
		if got := backendPath(path); got != want {
			t.Errorf("backendPath(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestCompletedBackendCallSurvivesClientCancellation(t *testing.T) {
	backend := newRecordingBackend(t)
	handler := newHandlerFor(t, backend, &stubAuth{})

	ctx, cancel := context.WithCancel(context.Background())
	request := httptest.NewRequest(http.MethodPost, "/api/plan", strings.NewReader(`{"prompt":"x"}`)).WithContext(ctx)
	request.Header.Set("Content-Type", "application/json")
	cancel()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	// A cancelled browser request must not abort the backend work: the SPA gives
	// up on long generations, but the plan is still produced and stored.
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if backend.path != "/plan" {
		t.Errorf("backend path = %q, want /plan", backend.path)
	}
}

func TestRejectsOversizedChunkedBodyWith413(t *testing.T) {
	backend := newRecordingBackend(t)
	handler := newHandlerFor(t, backend, &stubAuth{})

	oversized := bytes.Repeat([]byte("a"), int(MaxJSONBytes)+1)
	request := httptest.NewRequest(http.MethodPost, "/api/query", bytes.NewReader(oversized))
	request.Header.Set("Content-Type", "application/json")
	// Chunked upload: the limit trips while the backend call streams the body,
	// so the size check in requestBody cannot catch it.
	request.ContentLength = -1
	request.TransferEncoding = []string{"chunked"}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", recorder.Code)
	}
}

// failingTransport returns a response whose body errors after one read.
type failingTransport struct {
	header http.Header
}

func (f *failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     f.header,
		Body:       io.NopCloser(&failingReader{reads: 0}),
	}, nil
}

type failingReader struct {
	reads int
}

func (r *failingReader) Read(p []byte) (int, error) {
	if r.reads > 0 {
		return 0, errors.New("unexpected EOF")
	}
	r.reads++
	return copy(p, "partial"), nil
}

func TestAbortsDownstreamWhenBackendStreamFails(t *testing.T) {
	backend := newRecordingBackend(t)
	handler := newHandlerFor(t, backend, &stubAuth{})
	handler.Client = &http.Client{Transport: &failingTransport{
		header: http.Header{"Content-Type": []string{"application/pdf"}},
	}}

	defer func() {
		recovered := recover()
		if recovered != http.ErrAbortHandler {
			t.Fatalf("recover() = %v, want http.ErrAbortHandler", recovered)
		}
	}()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/plan/export", nil))
	t.Fatal("handler returned normally after a truncated backend response")
}
