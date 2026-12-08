package config

import (
	"bufio"
	"os"
	"strings"
)

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	FrontendURL    string
	UploadDir      string
	CookieSecure   bool
	AppEnv         string
	LogLevel       string
	SwaggerEnabled bool
}

func Load() *Config {
	loadEnvFile(".env")

	appEnv := strings.ToLower(getEnv("APP_ENV", "development"))
	swaggerDefault := "true"
	if appEnv == "production" || appEnv == "prod" {
		swaggerDefault = "false"
	}

	cfg := &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/pms?sslmode=disable"),
		JWTSecret:      getEnv("JWT_SECRET", "dev-pms-jwt-secret-key-2026"),
		FrontendURL:    getEnv("FRONTEND_URL", "http://localhost:3000"),
		UploadDir:      getEnv("UPLOAD_DIR", "uploads"),
		CookieSecure:   getEnv("COOKIE_SECURE", "false") == "true",
		AppEnv:         appEnv,
		LogLevel:       strings.ToLower(getEnv("LOG_LEVEL", "info")),
		SwaggerEnabled: strings.EqualFold(getEnv("SWAGGER_ENABLED", swaggerDefault), "true"),
	}

	// Ensure upload subdirectories exist
	subdirs := []string{"profiles", "logos", "projects", "tasks", "receipt"}
	for _, sub := range subdirs {
		_ = os.MkdirAll(cfg.UploadDir+"/"+sub, 0o755)
	}

	return cfg
}

func loadEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.TrimSpace(parts[1])
		v = strings.Trim(v, `"'`)
		if os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
