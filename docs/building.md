# Building & Running Langboard

This guide covers prerequisites, local development, running tests, building binaries, and cross-compiling Langboard.

## Prerequisites

- **Go 1.27+** — [Download Go](https://go.dev/dl/)
- **Google Gemini API Key** — Required for generating visual learning pages (obtain one from [Google AI Studio](https://aistudio.google.com/)).

## Environment Configuration

Copy the example environment file and add your Gemini API key:

```powershell
Copy-Item .env.example .env
```

On macOS/Linux:

```bash
cp .env.example .env
```

Available environment variables:

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `GEMINI_API_KEY` | Yes | — | Google Gemini API key used for `generateContent` requests |
| `GEMINI_MODEL` | No | `gemini-2.5-flash` | Gemini model ID to invoke |
| `PORT` | No | `8080` | HTTP port the Echo server listens on |

The server automatically loads `.env` from the repository root on startup without overriding variables already exported in your shell.

## Running in Development

Run the server directly from the repository root:

```powershell
go run ./cmd/langboard
```

Then open [http://localhost:8080](http://localhost:8080) in your browser.

## Running Tests & Static Checks

Run Go vet and all unit tests:

```powershell
go vet ./...
go test -v ./...
```

## Building a Binary

### Windows

```powershell
go build -o bin/langboard.exe ./cmd/langboard
.\bin\langboard.exe
```

### macOS / Linux

```bash
go build -o bin/langboard ./cmd/langboard
./bin/langboard
```

> **Note:** When running the compiled binary from a directory other than the repository root, ensure `frontend/` (and optionally `.env`) is accessible from the working directory, or set environment variables directly in your shell.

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
