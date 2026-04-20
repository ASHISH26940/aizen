package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBPath            string
	VaultPath         string
	Model             string
	MonthlyBudget     int
	DailyBudget       int
	APIKey            string
	GmailAccountsPath string
	OllamaBaseURL     string
	OllamaModel       string
}

var App Config

func Load() {
	err := godotenv.Load("app.env")
	if err != nil {
		log.Println("No app.env file found, using system env")
	}

	App = Config{
		DBPath:            getEnv("DB_PATH", "./data/aizen.db"),
		VaultPath:         getEnv("VAULT_PATH", "/home/kai/Documents/notes/dystopia"),
		Model:             getEnv("MODEL", "deepseek/deepseek-v3.2"),
		MonthlyBudget:     getEnvAsInt("MONTHLY_BUDGET", 100),
		DailyBudget:       getEnvAsInt("DAILY_BUDGET", 3),
		APIKey:            os.Getenv("OPENROUTER_API_KEY"),
		GmailAccountsPath: getEnv("GMAIL_ACCOUNTS_PATH", "./data/gmail_accounts.json"),
		OllamaBaseURL:     getEnv("OLLAMA_BASE_URL", getEnv("OLLAMA_URL", "http://127.0.0.1:11434")),
		OllamaModel:       getEnv("OLLAMA_MODEL", "qwen2.5-coder:3b"),
	}

	if App.APIKey == "" {
		log.Println("OPENROUTER_API_KEY not set; AI-powered commands will be unavailable")
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return fallback
}
