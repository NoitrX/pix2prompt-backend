package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort      string
	GinMode      string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPass       string
	DBName       string
	AdminAPIKey  string
	UploadDir    string
	CORSOrigins  []string
}

func Load() Config {
	_ = godotenv.Load()

	originsRaw := getEnv("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")
	var origins []string
	for _, o := range strings.Split(originsRaw, ",") {
		trimmed := strings.TrimRight(strings.TrimSpace(o), "/")
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return Config{
		AppPort:     getEnv("APP_PORT", "8080"),
		GinMode:     getEnv("GIN_MODE", "release"),
		DBHost:      getEnv("DB_HOST", "127.0.0.1"),
		DBPort:      getEnv("DB_PORT", "3306"),
		DBUser:      getEnv("DB_USER", "root"),
		DBPass:      os.Getenv("DB_PASS"),
		DBName:      getEnv("DB_NAME", "pix2prompt"),
		AdminAPIKey: getEnv("ADMIN_API_KEY", "pix2prompt-admin"),
		UploadDir:   getEnv("UPLOAD_DIR", "./storage/uploads"),
		CORSOrigins: origins,
	}
}

func getEnv(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	return val
}
