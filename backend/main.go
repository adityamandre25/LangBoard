package main

import (
	"bufio"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
)

type generateRequest struct {
	Prompt string `json:"prompt"`
}

type generateResponse struct {
	HTML  string `json:"html,omitempty"`
	Error string `json:"error,omitempty"`
}

type healthResponse struct {
	Status     string `json:"status"`
	Configured bool   `json:"configured"`
}

func loadEnvFile(paths ...string) {
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, val, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			val = strings.Trim(strings.TrimSpace(val), `"'`)
			if key != "" && os.Getenv(key) == "" {
				_ = os.Setenv(key, val)
			}
		}
		_ = f.Close()
		return
	}
}

func resolveFrontendDir() string {
	for _, dir := range []string{"../frontend", "frontend"} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return "../frontend"
}

func newEchoServer(client *GeminiClient) *echo.Echo {
	e := echo.New()
	e.HideBanner = true

	e.GET("/api/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, healthResponse{
			Status:     "ok",
			Configured: strings.TrimSpace(client.APIKey) != "",
		})
	})

	e.POST("/api/generate", func(c echo.Context) error {
		var req generateRequest
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, generateResponse{Error: "invalid JSON request body"})
		}

		prompt := strings.TrimSpace(req.Prompt)
		if prompt == "" {
			return c.JSON(http.StatusBadRequest, generateResponse{Error: "prompt cannot be empty"})
		}

		html, err := client.GenerateVisualHTML(c.Request().Context(), prompt)
		if err != nil {
			status := http.StatusBadGateway
			if errors.Is(err, errMissingAPIKey) {
				status = http.StatusServiceUnavailable
			}
			return c.JSON(status, generateResponse{Error: err.Error()})
		}

		return c.JSON(http.StatusOK, generateResponse{HTML: html})
	})

	e.Static("/", resolveFrontendDir())
	return e
}

func main() {
	loadEnvFile(".env", "../.env")

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	client := NewGeminiClientFromEnv()
	e := newEchoServer(client)
	if err := e.Start(":" + port); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}
