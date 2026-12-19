# Langboard

An AI-powered visual learning workspace built with **Go (Echo)**, the **Google Gemini API**, and a warm-cream vanilla **HTML/CSS/JavaScript** frontend.

Enter any topic or concept, and Langboard asks Gemini to generate a complete, self-contained HTML5 visual experience—with inline SVG diagrams, flowcharts, illustrated cards, and interactive animations—and renders it directly inside a sandboxed `<iframe>` canvas.

---

## Features

- **Interactive Visual Generation:** Turns natural-language prompts into self-contained HTML5/SVG/CSS/JS learning experiences.
- **Sandboxed Rendering:** Executes generated visuals inside `<iframe sandbox="allow-scripts">` via `srcdoc`, keeping scripts isolated from the host application DOM.
- **Clean HTML Enforcement:** Automatically strips accidental Markdown code fences and validates HTML structure before returning responses.
- **Warm-Cream Workspace UI:** Keyboard shortcuts (`Ctrl + Enter` / `Cmd + Enter`), quick-try example chips, **Generate**, **Regenerate**, and **Clear canvas** controls, plus loading and error banners.
- **Standard Go Project Layout:** Organized with `cmd/`, `internal/`, `frontend/`, and `docs/` for clean separation of concerns.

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
├── docs/
│   ├── api.md                  # API reference
│   ├── architecture.md         # Architecture & security model
│   └── building.md             # Build & deployment instructions
├── .env.example                # Environment variable template
├── go.mod
├── go.sum
├── LICENSE                     # MIT License
└── README.md
```

## Quick Start

### 1. Configure Environment

Copy `.env.example` to `.env` and set your `GEMINI_API_KEY`:

```powershell
Copy-Item .env.example .env
```

```env
GEMINI_API_KEY=your_gemini_api_key_here
GEMINI_MODEL=gemini-2.5-flash
PORT=8080
```

### 2. Run the Application

```powershell
go run ./cmd/langboard
```

Open [http://localhost:8080](http://localhost:8080) in your browser.

### 3. Build & Test

```powershell
go test ./...
go build -o bin/langboard.exe ./cmd/langboard
```

See [docs/building.md](docs/building.md) for cross-compilation, configuration details, and production notes.

## Documentation

- [Building & Running](docs/building.md) — Prerequisites, environment variables, testing, and binary builds
- [Architecture](docs/architecture.md) — Package layout, request lifecycle, and sandbox security model
- [API Reference](docs/api.md) — `GET /api/health` and `POST /api/generate` specifications

## Tech Stack

- **Backend:** Go 1.27 + [Echo v4](https://echo.labstack.com/)
- **AI:** Google Gemini `generateContent` REST API (default: `gemini-2.5-flash`)
- **Frontend:** Vanilla HTML5, CSS3, and JavaScript

## License

This project is licensed under the [MIT License](LICENSE).
