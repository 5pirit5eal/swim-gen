# BFF (Backend-for-Frontend) Service

Sits between the static frontend and the Go backend API: it applies the browser
facing security policy, authenticates the service-to-service hop, and forwards
everything below `/api` to the backend.

## Request pipeline

The order is load bearing. Every layer is registered once in `main.go`:

1. **Tracing** (`otelhttp`) — one span per request, trace context propagated to the backend.
2. **Request logging** — one structured entry per completed request, `/health` excluded.
3. **Security headers** — HSTS, `nosniff`, frame, referrer, permissions and COOP headers; `Cache-Control: no-store` on `/api`.
4. **CORS** — strict origin matching, preflights answered here (so they never consume rate limit budget).
5. **Rate limiting** — `/api` only.
6. **Proxy** — forwards to the backend, relays the response unchanged.

Go does not send `X-Powered-By`, so that header is simply absent.

## Authentication

Two independent credentials travel to the backend:

- **User**: the caller's `Authorization: Bearer <supabase token>` is passed through
  untouched. The backend verifies it; the BFF only decodes the `sub` claim for rate
  limiting and log correlation (`auth.SubjectFromRequest`).
- **Service**: a Google Identity token for `BACKEND_URL` in
  `X-Serverless-Authorization`, so Cloud Run accepts the hop. It stays separate
  from the user token.

`ENVIRONMENT=development` (or a missing `BACKEND_URL`) skips the identity token.
If token minting fails the request fails closed with `500` — it is never
forwarded unauthenticated.

## Rate limiting

100 requests per 15 minutes per key. The key is the decoded user id when a bearer
token is present, otherwise the client IP. Published as both `RateLimit-*` and
`X-RateLimit-*` headers; blocked requests get `429` plus `Retry-After`.

The client IP is the leftmost `X-Forwarded-For` entry. That is spoofable only by
callers that can reach the service directly, which IAM restricted invocation
prevents. State is in process memory, which is why the Cloud Run service is
capped at one instance (`deployments/*/1-services/bff.tf`).

## Proxying

- `/api/x` becomes `BACKEND_URL/x`; only the single leading prefix is stripped, the
  query string and method are preserved. Any other client header is dropped.
- Non-multipart bodies are forwarded byte for byte with
  `Content-Type: application/json` (limit 2 MB, `413` above). Uploads are streamed
  with their original `Content-Type`, boundary included, and `Content-Length`
  (limit 20 MB).
- Backend responses are relayed with their status, body and the media headers
  (`Content-Type`, `Content-Disposition`, `Etag`, `Vary`); errors are relayed too,
  only transport failures become `500`.
- The backend call is detached from the browser connection and bounded by a
  10 minute timeout: the SPA aborts long generations client side, but the plan
  must still be produced and stored.

## Configuration

| Variable | Default | Purpose |
| :--- | :--- | :--- |
| `BACKEND_URL` | — (required) | Backend base URL; also the identity token audience |
| `FRONTEND_URL` | — | Allowed browser origin(s), comma separated; scheme defaults to `https` |
| `PORT` | `8080` | Listen port |
| `ENVIRONMENT` | `production` | `development` skips service auth and logs text |
| `LOG_LEVEL` | `INFO` | `DEBUG`, `INFO`, `WARN`, `ERROR` |
| `GOOGLE_CLOUD_PROJECT` | — | Adds the trace link to log entries |
| `OTEL_SERVICE_NAME` | `swim-gen-bff` | Trace service name |
| `OTEL_TRACES_SAMPLER_ARG` | `1.0` | Sampling ratio, clamped to `[0, 1]` |

Locally: `go run . -env .env.development` (a missing file is ignored, real
environment variables win).

Tracing exports to Cloud Trace through the Google exporter, which is deprecated
upstream and archived after 2027-01-01. It matches the backend and needs no OTLP
collector; migrating both services is a separate task.

## Logging

JSON with `timestamp`/`severity`/`message` on Cloud Run (detected via `K_SERVICE`),
slog text locally. Request entries carry `traceId`, `logging.googleapis.com/trace`,
`user_id` and the `httpRequest`/`httpResponse` groups. `user_id` is only logged for
responses below `400`, so failed requests cannot inflate MAU counts. Tokens are
never logged.

## Tests

```bash
go test ./...                  # whole module
go test ./internal/proxy/      # one behaviour area while iterating
gofmt -l . && go vet ./...
```

The suite covers the behaviour that is easy to break: CORS matching and preflight
headers, rate limit keying and isolation, body limits and header relay, response
passthrough for error and text responses, and the logging fields. No test asserts
markdown, configuration or workflow contents.
