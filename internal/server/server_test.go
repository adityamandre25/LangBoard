package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"langboard/internal/gemini"
)

func TestHealthEndpoint(t *testing.T) {
	e := New(gemini.NewClient("", ""), "")

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var resp healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Status != "ok" || resp.Configured {
		t.Fatalf("unexpected health response: %+v", resp)
	}
}

func TestGenerateEndpointValidation(t *testing.T) {
	e := New(gemini.NewClient("", ""), "")

	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "empty prompt",
			body:       `{"prompt": "   "}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing api key",
			body:       `{"prompt": "Explain binary search"}`,
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d (body: %s)", tc.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}
