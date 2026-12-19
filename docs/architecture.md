# Architecture

Langboard follows the standard Go project layout, separating the binary entrypoint (`cmd/`), private application packages (`internal/`), static web assets (`frontend/`), and documentation (`docs/`).

## Directory Layout

```text
langboard/
├── cmd/
│   └── langboard/
│       └── main.go             # Application entrypoint: loads config, wires dependencies, starts HTTP server
├── internal/
│   ├── config/
│   │   └── config.go           # .env loader, environment resolution, frontend directory discovery
│   ├── gemini/
│   │   ├── client.go           # Google Gemini REST API client and HTML fence cleanup/validation
│   │   └── client_test.go      # Unit tests for HTML cleanup and validation
│   └── server/
│       ├── server.go           # Echo HTTP server, /api/* routes, static frontend serving
│       └── server_test.go      # HTTP handler unit tests
├── frontend/
│   ├── index.html              # Workspace UI and sandboxed <iframe> canvas
│   ├── style.css               # Warm-cream theme styling
│   └── script.js               # Prompt submission, controls, and iframe srcdoc rendering
├── docs/
│   ├── api.md                  # HTTP API reference
│   ├── architecture.md         # System architecture and security model
│   └── building.md             # Build, test, and deployment instructions
├── .env.example                # Environment variable template
├── .gitignore
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```

## Request Flow

1. **Static UI Delivery:** Echo serves `frontend/` at `/` (`index.html`, `style.css`, `script.js`).
2. **Prompt Submission:** The user enters a topic or clicks an example chip in the browser, which sends `POST /api/generate` with `{ "prompt": "..." }`.
3. **AI Generation:** `internal/server` delegates the prompt to `internal/gemini.Client.GenerateVisualHTML`, which calls the Gemini `generateContent` endpoint with a system instruction requiring self-contained HTML5 (inline `<style>`, inline `<script>`, and inline SVG).
4. **Sanitization & Validation:** `cleanGeneratedHTML` strips accidental Markdown code fences (` ```html ... ``` `) and verifies that the response contains HTML markup before returning it.
5. **Sandboxed Rendering:** The frontend assigns the returned HTML string to `<iframe id="canvas-frame" sandbox="allow-scripts">` via `srcdoc`.

## Security Model

- **API Key Isolation:** `GEMINI_API_KEY` is read exclusively by the Go backend and sent via the `x-goog-api-key` header; it is never exposed to the browser.
- **Sandboxed Canvas:** Generated HTML runs inside `<iframe sandbox="allow-scripts">` without `allow-same-origin`. Scripts inside generated visuals can animate and respond to user interactions, but cannot access the parent page DOM, cookies, or local storage.
