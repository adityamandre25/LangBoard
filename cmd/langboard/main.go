package main

import (
	"errors"
	"log"
	"net/http"

	"langboard/internal/config"
	"langboard/internal/gemini"
	"langboard/internal/server"
)

func main() {
	cfg := config.Load()

	client := gemini.NewClient(cfg.GeminiAPIKey, cfg.GeminiModel)
	e := server.New(client, cfg.FrontendDir)

	if err := e.Start(":" + cfg.Port); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}
