# Project Context: High-Performance URL-to-PNG Rendering API

## Mission
Build a minimal-resource, high-throughput HTTP API that receives a URL and returns a PNG screenshot of the rendered page.

## Product Goal
Given a request with a target URL, render the page in a controlled browser environment and respond with PNG bytes.

## Core Requirements
- Input: URL via HTTP API
- Output: PNG image
- Performance: low latency under sustained load
- Resource efficiency: low CPU and memory footprint per request
- Safety: prevent SSRF abuse and hostile page behavior
- Reliability: graceful timeout and clear error responses

## Suggested Technical Direction
Use Go + chromedp (Chrome DevTools Protocol).

Why this stack:
- Go runtime is efficient for API services.
- chromedp avoids extra framework overhead and talks CDP directly.
- Easy to control browser lifecycle, timeouts, and memory-conservative behavior.

Alternative:
- Node.js + Playwright if faster iteration is preferred over resource efficiency.

## API Contract (v1)
### Endpoint
- POST /render

### Request JSON
```json
{
  "url": "https://example.com",
  "width": 1280,
  "height": 720,
  "fullPage": false,
  "timeoutMs": 10000,
  "deviceScaleFactor": 1
}
```

### Request Validation Rules
- url is required and must be http or https.
- width: 320 to 2560 (default 1280)
- height: 240 to 2560 (default 720)
- fullPage: optional (default false)
- timeoutMs: 1000 to 30000 (default 10000)
- deviceScaleFactor: 1 to 2 (default 1)

### Successful Response
- Status: 200
- Content-Type: image/png
- Body: raw PNG bytes

### Error Response
- JSON body:
```json
{
  "error": "validation_error|timeout|navigation_failed|blocked_url|internal_error",
  "message": "human-readable detail"
}
```

## Performance and Resource Strategy
### Browser Lifecycle
- Keep one long-lived headless browser process.
- Use a bounded context/page worker pool.
- Reuse tabs/targets where possible.
- Cap concurrent renders to avoid memory thrashing.

### Rendering Optimizations
- Block heavy resource types when not required:
  - media, fonts, trackers, ads, websocket where possible
- Use lightweight Chromium flags:
  - --headless=new
  - --disable-gpu
  - --disable-dev-shm-usage
  - --no-first-run
  - --no-default-browser-check
  - --disable-background-networking
  - --disable-background-timer-throttling
  - --disable-renderer-backgrounding
- Prefer wait-until strategy:
  - DOMContentLoaded + small settle delay (150 to 400 ms)
  - avoid full network idle waits for ad-heavy pages

### Memory Controls
- Enforce max in-flight renders.
- Hard timeout per request.
- Kill and recycle browser process on unhealthy state.
- Limit max PNG dimensions and total pixel count.

### Caching (Optional, v1.1)
- Cache by hash(url + viewport + flags) for short TTL (15 to 120 seconds).
- Include cache hit headers for observability.

## Security Model
### SSRF Protection
- Only allow http and https schemes.
- Resolve DNS and reject private/link-local/loopback IP ranges.
- Optionally maintain allowlist or denylist policies.
- Block redirects to private/internal addresses.

### Navigation Safety
- Disable file://, data://, and other unsafe schemes.
- Abort downloads and popup windows.
- Disable or restrict JavaScript features only if compatible with rendering goals.

### Abuse Protection
- Add per-IP or token rate limits.
- Add max request body size.
- Add authentication if exposed publicly.

## Observability
- Structured logs with request id.
- Metrics:
  - render_duration_ms (histogram)
  - render_success_total / render_error_total
  - browser_restarts_total
  - active_renders
  - queue_depth
- Health endpoints:
  - GET /healthz (liveness)
  - GET /readyz (readiness)

## Reliability and SLO Targets
- p50 render latency: <= 700 ms (warm browser, simple pages)
- p95 render latency: <= 2500 ms
- error rate: < 1% under expected load
- memory growth: stable over prolonged soak tests

## Implementation Plan
1. Bootstrap Go service with router and config.
2. Add request validation and strict URL parser.
3. Implement browser manager with a bounded worker pool.
4. Implement render handler returning image/png bytes.
5. Add timeout, cancellation, and panic-safe recovery.
6. Add SSRF guard and redirect checks.
7. Add logs, metrics, and health endpoints.
8. Add load tests and soak tests.
9. Tune pool size and Chromium flags based on profiling.
10. Containerize with slim base image and non-root user.

## Suggested Repository Layout
- cmd/api/main.go
- internal/config/config.go
- internal/http/handler_render.go
- internal/http/handler_health.go
- internal/render/browser_manager.go
- internal/render/renderer.go
- internal/security/url_guard.go
- internal/metrics/metrics.go
- internal/model/types.go
- test/load/render_load_test.js or k6 script
- Dockerfile
- Makefile

## Default Runtime Configuration
- PORT=8080
- MAX_CONCURRENCY=4
- REQUEST_TIMEOUT_MS=10000
- BROWSER_RESTART_AFTER=1000
- MAX_WIDTH=2560
- MAX_HEIGHT=2560
- BLOCK_PRIVATE_NETWORKS=true

## Acceptance Criteria (v1)
- POST /render returns valid PNG for reachable public URLs.
- Validation rejects invalid URL and invalid dimensions.
- Requests timeout cleanly with deterministic error payload.
- Service remains responsive under concurrent load (no crash, no runaway memory).
- SSRF checks prevent access to localhost and private ranges.

## Copy-Paste Prompt For Vibe Coding Sessions
Use this prompt when starting implementation with an AI coding assistant:

"Build a Go API service using chromedp that exposes POST /render and returns PNG bytes of a rendered URL. Implement strict validation, SSRF protection, bounded concurrency, hard per-request timeout, health endpoints, and structured logs. Optimize for low memory and stable throughput. Include Dockerfile, Makefile, and basic load test script."
