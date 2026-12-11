package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultGeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"
	defaultGeminiModel   = "gemini-2.5-flash"
)

const geminiSystemInstruction = `You are an expert educational visual designer and front-end engineer.
Your task is to transform the user's topic or prompt into a complete, standalone, interactive HTML5 visual learning experience.

Requirements:
1. Return ONLY valid, complete HTML5 starting with <!DOCTYPE html> and ending with </html>.
2. Embed all CSS inside a <style> tag and all JavaScript inside a <script> tag. Do NOT rely on external CDNs, external scripts, or external stylesheets so the page is 100% self-contained.
3. Create rich, visually appealing educational content: use custom inline SVG diagrams, flowcharts, illustrated cards, step-by-step visualizers, interactive toggles/sliders/simulations, and smooth CSS/JS animations wherever appropriate.
4. Make the layout responsive so it looks great at any viewport width, with clear typography, generous spacing, and high-contrast readable text on a clean light/ivory canvas (#FFFCF5 or #FFFFFF).
5. Do NOT return plain text, Markdown, explanations outside the HTML, or wrap the output in markdown code fences like ` + "```html" + ` or ` + "```" + `.`

var errMissingAPIKey = errors.New("GEMINI_API_KEY environment variable is not set")

type GeminiClient struct {
	APIKey     string
	Model      string
	BaseURL    string
	HTTPClient *http.Client
}

func NewGeminiClientFromEnv() *GeminiClient {
	model := strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
	if model == "" {
		model = defaultGeminiModel
	}
	return &GeminiClient{
		APIKey:  strings.TrimSpace(os.Getenv("GEMINI_API_KEY")),
		Model:   model,
		BaseURL: defaultGeminiBaseURL,
		HTTPClient: &http.Client{
			Timeout: 90 * time.Second,
		},
	}
}

type geminiRequest struct {
	SystemInstruction *geminiContent       `json:"systemInstruction,omitempty"`
	Contents          []geminiContent      `json:"contents"`
	GenerationConfig  *geminiGenerationCfg `json:"generationConfig,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiGenerationCfg struct {
	Temperature     float64 `json:"temperature,omitempty"`
	MaxOutputTokens int     `json:"maxOutputTokens,omitempty"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []geminiPart `json:"parts"`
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

func (c *GeminiClient) GenerateVisualHTML(ctx context.Context, prompt string) (string, error) {
	if strings.TrimSpace(c.APIKey) == "" {
		return "", errMissingAPIKey
	}

	reqBody := geminiRequest{
		SystemInstruction: &geminiContent{
			Parts: []geminiPart{{Text: geminiSystemInstruction}},
		},
		Contents: []geminiContent{
			{
				Role:  "user",
				Parts: []geminiPart{{Text: prompt}},
			},
		},
		GenerationConfig: &geminiGenerationCfg{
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

	var parsed geminiResponse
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
	for _, part := range parsed.Candidates[0].Content.Parts {
		combined.WriteString(part.Text)
	}

	html, err := cleanGeneratedHTML(combined.String())
	if err != nil {
		return "", err
	}
	return html, nil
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
