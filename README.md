# Langboard

An AI-powered visual learning workspace built with Go (Echo), the Gemini API, and a warm-cream HTML/CSS/JavaScript frontend.

Enter any topic or concept, and Langboard asks Gemini to generate a complete, self-contained HTML5 visual experience—with inline SVG diagrams, flowcharts, illustrated cards, and interactive animations—and renders it directly inside a sandboxed `<iframe>` canvas.

## Project Structure

```text
langboard/
├── backend/
│   ├── go.mod          # Go module (github.com/labstack/echo/v4)
│   ├── go.sum
│   ├── main.go         # Echo HTTP server, .env loader, API routes, static serving
│   └── gemini.go       # Gemini REST API client and HTML cleanup/validation
├── frontend/
│   ├── index.html      # Workspace UI and sandboxed iframe canvas
│   ├── style.css       # Warm-cream theme styling
│   └── script.js       # Prompt handling, API requests, and iframe rendering
├── .env                # Local environment variables (gitignored)
├── .env.example        # Environment variable template
└── .gitignore
```

## Tech Stack

- **Backend:** Go + [Echo v4](https://echo.labstack.com/)
- **AI:** Google Gemini `generateContent` REST API (default model: `gemini-2.5-flash`)
- **Frontend:** Vanilla HTML, CSS, and JavaScript
- **Rendering:** Sandboxed `<iframe sandbox="allow-scripts">` via `srcdoc`

## Getting Started

### 1. Configure Environment Variables

Add your Gemini API key to `.env` (or copy `.env.example` to `.env`):

```env
GEMINI_API_KEY=your_gemini_api_key_here
GEMINI_MODEL=gemini-2.5-flash
PORT=8080
```

The backend automatically reads `.env` on startup (and respects any variables already set in your shell environment).

### 2. Run the Application

The Echo backend serves both the `/api/*` endpoints and the `frontend/` static files:

```powershell
cd backend
go run .
```

Then open [http://localhost:8080](http://localhost:8080) in your browser.

## API Endpoints

- `GET /api/health` — Returns server status and whether `GEMINI_API_KEY` is configured:
  ```json
  { "status": "ok", "configured": true }
  ```
- `POST /api/generate` — Accepts `{ "prompt": "..." }` and returns `{ "html": "..." }` on success or `{ "error": "..." }` on failure.

## Features & Design

- **Warm Cream Palette:** `#F5F0E6` background, `#FFFCF5` canvas, `#292720` primary text, `#827B70` secondary text, `#E5DED0` borders, and `#49382C` buttons.
- **Workspace Controls:** Prompt textarea with `Ctrl + Enter` / `Cmd + Enter` shortcut, quick-try example chips, **Generate**, **Regenerate**, and **Clear canvas** buttons, plus loading and error states.
- **Sandboxed Rendering:** Generated HTML/CSS/JS runs inside `<iframe sandbox="allow-scripts">` using `srcdoc` so scripts can animate and respond to interactions without accessing the main application DOM.
- **Clean HTML Enforcement:** `cleanGeneratedHTML` in `backend/gemini.go` strips accidental Markdown code fences (` ```html ... ``` `) and validates that the output is HTML before returning it.
