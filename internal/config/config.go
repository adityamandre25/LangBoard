package config

import (
	"bufio"
	"os"
	"strings"
)

const (
	defaultPort        = "8080"
	defaultGeminiModel = "gemini-2.5-flash"
)

// Config holds runtime configuration for the Langboard server.
type Config struct {
	Port         string
	FrontendDir  string
	GeminiAPIKey string
	GeminiModel  string
}

// Load reads environment variables (falling back to a local .env file if present)
// and returns the resolved application configuration.
func Load() Config {
	loadEnvFile(".env", "../../.env", "../.env")

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = defaultPort
	}

	model := strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
	if model == "" {
		model = defaultGeminiModel
	}

	return Config{
		Port:         port,
		FrontendDir:  resolveFrontendDir(),
		GeminiAPIKey: strings.TrimSpace(os.Getenv("GEMINI_API_KEY")),
		GeminiModel:  model,
	}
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
	for _, dir := range []string{"frontend", "../../frontend", "../frontend"} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return "frontend"
}
