package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const googleClientIDEnv = "GSUS_GOOGLE_CLIENT_ID"

type appConfig struct {
	GoogleOAuthClientID string `json:"google_oauth_client_id"`
}

func configFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find the user's home directory: %w", err)
	}
	if homeDir == "" {
		return "", errors.New("the user's home directory is empty")
	}
	return filepath.Join(homeDir, ".gsus", "config.json"), nil
}

func loadGoogleClientID() (string, error) {
	if clientID := strings.TrimSpace(os.Getenv(googleClientIDEnv)); clientID != "" {
		return clientID, nil
	}

	path, err := configFilePath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("read %s: %w", path, err)
	}

	var config appConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return "", fmt.Errorf("parse %s: %w", path, err)
	}
	return strings.TrimSpace(config.GoogleOAuthClientID), nil
}

func missingClientIDMessage() string {
	path, err := configFilePath()
	if err != nil {
		return "Google OAuth is not configured; set " + googleClientIDEnv + " for the daemon."
	}
	return fmt.Sprintf("Google OAuth is not configured. Set %q in %s (for example, {\"google_oauth_client_id\":\"YOUR_DESKTOP_CLIENT_ID\"}) or set %s for the daemon.",
		"google_oauth_client_id", path, googleClientIDEnv)
}
