package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"langboard/internal/gemini"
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

// New creates and configures the Echo HTTP server for API routes and static frontend assets.
func New(client *gemini.Client, frontendDir string) *echo.Echo {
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
			if errors.Is(err, gemini.ErrMissingAPIKey) {
				status = http.StatusServiceUnavailable
			}
			return c.JSON(status, generateResponse{Error: err.Error()})
		}

		return c.JSON(http.StatusOK, generateResponse{HTML: html})
	})

	if frontendDir != "" {
		e.Static("/", frontendDir)
	}

	return e
}
