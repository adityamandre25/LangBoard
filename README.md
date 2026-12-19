# Langboard

An AI-powered visual learning workspace built with **Go (Echo)**, the **Google Gemini API**, and a warm-cream vanilla **HTML/CSS/JavaScript** frontend.

Enter any topic or concept, and Langboard asks Gemini to generate a complete, self-contained HTML5 visual experience—with inline SVG diagrams, flowcharts, illustrated cards, and interactive animations—and renders it directly inside a sandboxed `<iframe>` canvas.

---

## Features

- **Interactive Visual Generation:** Turns natural-language prompts into self-contained HTML5/SVG/CSS/JS learning experiences.
- **Sandboxed Rendering:** Executes generated visuals inside `<iframe sandbox="allow-scripts">` via `srcdoc`, keeping scripts isolated from the host application DOM.
- **Clean HTML Enforcement:** Automatically strips accidental Markdown code fences and validates HTML structure before returning responses.
- **Warm-Cream Workspace UI:** Keyboard shortcuts (`Ctrl + Enter` / `Cmd + Enter`), quick-try example chips, **Generate**, **Regenerate**, and **Clear canvas** controls, plus loading and error banners.
- **Standard Go Project Layout:** Organized with `cmd/` and `internal/` packages for clean separation of concerns.

## Project Structure

```text
langboard/
├── cmd/
│   └── langboard/
│       └── main.go             # Application entrypoint
├── internal/
│   ├── config/                 # Environment & .env configuration
│   ├── gemini/                 # Gemini REST client & HTML sanitizer
│   └── server/                 # Echo HTTP server & API handlers
├── frontend/                   # Static workspace UI (HTML, CSS, JS)
├── .env.example                # Environment variable template
├── go.mod
├── go.sum
├── LICENSE                     # MIT License
└── README.md
```

## Prerequisites

- **Go 1.27+** — [Download Go](https://go.dev/dl/)
- **Google Gemini API Key** — Obtain one from [Google AI Studio](https://aistudio.google.com/)

## Configuration

Copy `.env.example` to `.env` and add your Gemini API key:

```powershell
Copy-Item .env.example .env
```

```env
GEMINI_API_KEY=your_gemini_api_key_here
GEMINI_MODEL=gemini-2.5-flash
PORT=8080
```

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `GEMINI_API_KEY` | Yes | — | Google Gemini API key used for `generateContent` requests |
| `GEMINI_MODEL` | No | `gemini-2.5-flash` | Gemini model ID to invoke |
| `PORT` | No | `8080` | HTTP port the Echo server listens on |

The server automatically loads `.env` from the repository root on startup without overriding variables already set in your shell.

## Running & Building

### Run in Development

```powershell
go run ./cmd/langboard
```

Then open [http://localhost:8080](http://localhost:8080) in your browser.

### Run Tests & Vet

```powershell
go vet ./...
go test -v ./...
```

### Build a Binary

**Windows:**

```powershell
go build -o bin/langboard.exe ./cmd/langboard
.\bin\langboard.exe
```

**macOS / Linux:**

```bash
go build -o bin/langboard ./cmd/langboard
./bin/langboard
```

> **Note:** When running a compiled binary outside the repository root, ensure `frontend/` (and optionally `.env`) is accessible from the working directory, or set environment variables directly in your shell.

### Cross-Compilation

Build for Linux (`amd64`) from Windows PowerShell:

```powershell
$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -o bin/langboard-linux-amd64 ./cmd/langboard
```

Build for macOS (`arm64`) from Windows PowerShell:

```powershell
$env:GOOS = "darwin"
$env:GOARCH = "arm64"
go build -o bin/langboard-darwin-arm64 ./cmd/langboard
```

## API Endpoints

- `GET /api/health` — Returns server status and whether `GEMINI_API_KEY` is configured:
  ```json
  { "status": "ok", "configured": true }
  ```
- `POST /api/generate` — Accepts `{ "prompt": "..." }` and returns `{ "html": "..." }` on success (`200 OK`) or `{ "error": "..." }` on failure (`400` / `502` / `503`).

## Tech Stack

- **Backend:** Go 1.27 + [Echo v4](https://echo.labstack.com/)
- **AI:** Google Gemini `generateContent` REST API (default: `gemini-2.5-flash`)
- **Frontend:** Vanilla HTML5, CSS3, and JavaScript

## License

This project is licensed under the [MIT License](LICENSE).
