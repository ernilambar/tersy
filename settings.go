package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const appIdentifier = "net.nilambar.nota"

const (
	themeSystem = "system"
	themeLight  = "light"
	themeDark   = "dark"
)

const (
	defaultEmailGreeting  = "Hi,"
	defaultEmailSignOff   = "Regards,"
	maxCustomInstructions = 2000
)

type Settings struct {
	Endpoint           string `json:"endpoint"`
	APIKey             string `json:"apiKey"`
	Model              string `json:"model"`
	Theme              string `json:"theme"`
	CustomInstructions string `json:"customInstructions"`
	EmailGreeting      string `json:"emailGreeting"`
	EmailSignOff       string `json:"emailSignOff"`
}

type SettingsView struct {
	Endpoint           string `json:"endpoint"`
	APIKey             string `json:"apiKey"`
	Model              string `json:"model"`
	Theme              string `json:"theme"`
	CustomInstructions string `json:"customInstructions"`
	EmailGreeting      string `json:"emailGreeting"`
	EmailSignOff       string `json:"emailSignOff"`
	HasAPIKey          bool   `json:"hasApiKey"`
}

// normalizeTheme maps stored values onto the three supported preferences.
// Unknown or missing values fall back to following the system appearance.
func normalizeTheme(theme string) string {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case themeLight:
		return themeLight
	case themeDark:
		return themeDark
	default:
		return themeSystem
	}
}

func defaultSettings() Settings {
	return Settings{
		Theme:         themeSystem,
		EmailGreeting: defaultEmailGreeting,
		EmailSignOff:  defaultEmailSignOff,
	}
}

// normalizeWritingText trims the value, normalizes CRLF line endings, and
// removes trailing whitespace from every line.
func normalizeWritingText(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	lines := strings.Split(value, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// normalizeWritingFields normalizes the writing settings in place and rejects
// custom instructions beyond the supported length.
func normalizeWritingFields(settings *Settings) error {
	settings.CustomInstructions = normalizeWritingText(settings.CustomInstructions)
	settings.EmailGreeting = normalizeWritingText(settings.EmailGreeting)
	settings.EmailSignOff = normalizeWritingText(settings.EmailSignOff)
	if utf8.RuneCountInString(settings.CustomInstructions) > maxCustomInstructions {
		return errors.New("Custom instructions must be 2,000 characters or fewer.")
	}
	return nil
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
		return defaultSettings()
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return defaultSettings()
	}
	settings := defaultSettings()
	if err := json.Unmarshal(raw, &settings); err != nil {
		return defaultSettings()
	}
	settings.Theme = normalizeTheme(settings.Theme)
	return settings
}

func writeSettings(settings Settings) error {
	settings.Theme = normalizeTheme(settings.Theme)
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
