# API Reference

The Langboard backend exposes a minimal JSON API under `/api/*` alongside static frontend assets at `/`.

## `GET /api/health`

Returns server health status and whether a Gemini API key is configured.

### Response (`200 OK`)

```json
{
  "status": "ok",
  "configured": true
}
```

| Field | Type | Description |
| --- | --- | --- |
| `status` | `string` | Always `"ok"` when the server is running |
| `configured` | `boolean` | `true` if `GEMINI_API_KEY` is non-empty |

---

## `POST /api/generate`

Generates a self-contained interactive HTML5 visual learning page for the provided topic or prompt.

### Request Body

```json
{
  "prompt": "How does a binary search tree work?"
}
```

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `prompt` | `string` | Yes | Topic or concept to visualize (must be non-empty after trimming whitespace) |

### Responses

#### `200 OK`

```json
{
  "html": "<!DOCTYPE html><html>...</html>"
}
```

#### `400 Bad Request`

Returned when the request body is invalid JSON or `prompt` is empty:

```json
{
  "error": "prompt cannot be empty"
}
```

#### `503 Service Unavailable`

Returned when `GEMINI_API_KEY` is not set:

```json
{
  "error": "GEMINI_API_KEY environment variable is not set"
}
```

#### `502 Bad Gateway`

Returned when the upstream Gemini API request fails, is blocked by safety filters, or returns non-HTML output:

```json
{
  "error": "generated output was not valid HTML"
}
```

### Example (`curl`)

```bash
curl -X POST http://localhost:8080/api/generate \
  -H "Content-Type: application/json" \
  -d '{"prompt": "Visualize bubble sort step by step"}'
```
