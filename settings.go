package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const appIdentifier = "net.nilambar.nota"

type Settings struct {
	Endpoint string `json:"endpoint"`
	APIKey   string `json:"apiKey"`
	Model    string `json:"model"`
}

type SettingsView struct {
	Endpoint  string `json:"endpoint"`
	APIKey    string `json:"apiKey"`
	Model     string `json:"model"`
	HasAPIKey bool   `json:"hasApiKey"`
}

func configDir() (string, error) {
	dir := strings.TrimSpace(application.Path(application.PathConfigHome))
	if dir == "" {
		return "", errors.New("Could not resolve config directory.")
	}
	return filepath.Join(dir, appIdentifier), nil
}

func settingsPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

func readSettings() Settings {
	path, err := settingsPath()
	if err != nil {
		return Settings{}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Settings{}
	}
	var settings Settings
	if err := json.Unmarshal(raw, &settings); err != nil {
		return Settings{}
	}
	return settings
}

func writeSettings(settings Settings) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	parent := filepath.Dir(path)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return errors.New("Could not create config directory: " + err.Error())
	}
	if err := os.Chmod(parent, 0o700); err != nil {
		return errors.New("Could not secure config directory: " + err.Error())
	}

	encoded, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return errors.New("Could not encode settings: " + err.Error())
	}
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		return errors.New("Could not write settings: " + err.Error())
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return errors.New("Could not secure settings file: " + err.Error())
	}
	return nil
}
