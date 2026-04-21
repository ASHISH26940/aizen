package webpreview

import (
	"encoding/json"
	"os"
	"path/filepath"
)

var (
	API_URL         = "https://kaizol.in"
	VERSION         = "0.5.0"
	MAX_UPLOAD_SIZE = 1024 * 1024 * 50 // 50MB
	DEFAULT_TTL     = 24               // hours
)

func init() {
	if envUrl := os.Getenv("WEBPREVIEW_API_URL"); envUrl != "" {
		API_URL = envUrl
	}
}

type AuthConfig struct {
	Token    string `json:"token"`
	Username string `json:"username"`
}

func getAuthFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".webpreview", "auth.json")
}

func GetAuth() *AuthConfig {
	path := getAuthFilePath()
	if path == "" {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	var auth AuthConfig
	if err := json.Unmarshal(data, &auth); err != nil {
		return nil
	}

	return &auth
}

func SaveAuth(auth AuthConfig) error {
	path := getAuthFilePath()
	if path == "" {
		return os.ErrNotExist
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(auth, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func RemoveAuth() error {
	path := getAuthFilePath()
	if path == "" {
		return nil
	}
	err := os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
