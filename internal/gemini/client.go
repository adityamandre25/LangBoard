package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://generativelanguage.googleapis.com/v1beta"
	defaultModel   = "gemini-2.5-flash"
)

const systemInstruction = `You are an expert educational visual designer and front-end engineer.
Your task is to transform the user's topic or prompt into a complete, standalone, interactive HTML5 visual learning experience.

Requirements:
1. Return ONLY valid, complete HTML5 starting with <!DOCTYPE html> and ending with </html>.
2. Embed all CSS inside a <style> tag and all JavaScript inside a <script> tag. Do NOT rely on external CDNs, external scripts, or external stylesheets so the page is 100% self-contained.
3. Create rich, visually appealing educational content: use custom inline SVG diagrams, flowcharts, illustrated cards, step-by-step visualizers, interactive toggles/sliders/simulations, and smooth CSS/JS animations wherever appropriate.
4. Make the layout responsive so it looks great at any viewport width, with clear typography, generous spacing, and high-contrast readable text on a clean light/ivory canvas (#FFFCF5 or #FFFFFF).
5. Do NOT return plain text, Markdown, explanations outside the HTML, or wrap the output in markdown code fences like ` + "```html" + ` or ` + "```" + `.`

// ErrMissingAPIKey is returned when GEMINI_API_KEY is not configured.
var ErrMissingAPIKey = errors.New("GEMINI_API_KEY environment variable is not set")

// Client communicates with the Google Gemini generateContent REST API.
type Client struct {
	APIKey     string
	Model      string
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient constructs a Gemini API client with sensible defaults.
func NewClient(apiKey, model string) *Client {
	m := strings.TrimSpace(model)
	if m == "" {
		m = defaultModel
	}
	return &Client{
		APIKey:  strings.TrimSpace(apiKey),
		Model:   m,
		BaseURL: defaultBaseURL,
		HTTPClient: &http.Client{
			Timeout: 90 * time.Second,
		},
	}
}

type generateRequest struct {
	SystemInstruction *content       `json:"systemInstruction,omitempty"`
	Contents          []content      `json:"contents"`
	GenerationConfig  *generationCfg `json:"generationConfig,omitempty"`
}

type content struct {
	Role  string `json:"role,omitempty"`
	Parts []part `json:"parts"`
}

type part struct {
	Text string `json:"text"`
}

type generationCfg struct {
	Temperature     float64 `json:"temperature,omitempty"`
	MaxOutputTokens int     `json:"maxOutputTokens,omitempty"`
}

type generateResponse struct {
	Candidates []struct {
		Content struct {
			Parts []part `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback *struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback,omitempty"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error,omitempty"`
}

// GenerateVisualHTML requests a self-contained HTML5 visual learning page for the given prompt.
func (c *Client) GenerateVisualHTML(ctx context.Context, prompt string) (string, error) {
	if strings.TrimSpace(c.APIKey) == "" {
		return "", ErrMissingAPIKey
	}

	reqBody := generateRequest{
		SystemInstruction: &content{
			Parts: []part{{Text: systemInstruction}},
		},
		Contents: []content{
			{
				Role:  "user",
				Parts: []part{{Text: prompt}},
			},
		},
		GenerationConfig: &generationCfg{
			Temperature:     0.7,
			MaxOutputTokens: 16384,
		},
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal gemini request: %w", err)
	}

	endpoint := fmt.Sprintf("%s/models/%s:generateContent", strings.TrimRight(c.BaseURL, "/"), c.Model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("create gemini request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("call gemini api: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("read gemini response: %w", err)
	}

	var parsed generateResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		if resp.StatusCode >= 400 {
			return "", fmt.Errorf("gemini api returned status %d", resp.StatusCode)
		}
		return "", fmt.Errorf("parse gemini response: %w", err)
	}

	if parsed.Error != nil {
		return "", fmt.Errorf("gemini api error (%d %s): %s", parsed.Error.Code, parsed.Error.Status, parsed.Error.Message)
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("gemini api returned status %d", resp.StatusCode)
	}
	if parsed.PromptFeedback != nil && parsed.PromptFeedback.BlockReason != "" {
		return "", fmt.Errorf("prompt blocked by safety filter: %s", parsed.PromptFeedback.BlockReason)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("gemini returned no content")
	}

	var combined strings.Builder
	for _, p := range parsed.Candidates[0].Content.Parts {
		combined.WriteString(p.Text)
	}

	return cleanGeneratedHTML(combined.String())
}

func cleanGeneratedHTML(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)

	if strings.HasPrefix(cleaned, "```") {
		if idx := strings.Index(cleaned, "\n"); idx != -1 {
			cleaned = cleaned[idx+1:]
		} else {
			cleaned = strings.TrimPrefix(cleaned, "```html")
			cleaned = strings.TrimPrefix(cleaned, "```HTML")
			cleaned = strings.TrimPrefix(cleaned, "```")
		}
		cleaned = strings.TrimSpace(cleaned)
	}

	if strings.HasSuffix(cleaned, "```") {
		cleaned = strings.TrimSuffix(cleaned, "```")
		cleaned = strings.TrimSpace(cleaned)
	}

	lower := strings.ToLower(cleaned)
	if cleaned == "" || (!strings.Contains(lower, "<html") && !strings.Contains(lower, "<!doctype") && !strings.Contains(lower, "<body") && !strings.Contains(lower, "<div")) {
		return "", errors.New("generated output was not valid HTML")
	}

	return cleaned, nil
}
