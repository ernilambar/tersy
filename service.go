package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type ConnectionInput struct {
	Endpoint string `json:"endpoint"`
	APIKey   string `json:"apiKey"`
	Model    string `json:"model"`
}

type GenerateRequest struct {
	Input string `json:"input"`
	Tone  string `json:"tone"`
	Mode  string `json:"mode"`
}

type GenerateResult struct {
	OK      bool           `json:"ok"`
	Output  string         `json:"output,omitempty"`
	Meta    map[string]any `json:"meta,omitempty"`
	Message string         `json:"message,omitempty"`
}

type TestResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

type TersyService struct{}

func (s *TersyService) GetSettings() SettingsView {
	settings := readSettings()
	return SettingsView{
		Endpoint:           settings.Endpoint,
		Model:              settings.Model,
		Theme:              normalizeTheme(settings.Theme),
		CustomInstructions: settings.CustomInstructions,
		EmailGreeting:      settings.EmailGreeting,
		EmailSignOff:       settings.EmailSignOff,
		HasAPIKey:          strings.TrimSpace(settings.APIKey) != "",
	}
}

func (s *TersyService) SaveSettings(settings Settings) error {
	existing := readSettings()
	apiKey := strings.TrimSpace(settings.APIKey)
	if apiKey == "" {
		apiKey = existing.APIKey
	}
	theme := strings.TrimSpace(settings.Theme)
	if theme == "" {
		theme = existing.Theme
	}
	next := Settings{
		Endpoint:           strings.TrimSpace(settings.Endpoint),
		APIKey:             apiKey,
		Model:              strings.TrimSpace(settings.Model),
		Theme:              normalizeTheme(theme),
		CustomInstructions: settings.CustomInstructions,
		EmailGreeting:      settings.EmailGreeting,
		EmailSignOff:       settings.EmailSignOff,
	}
	if err := normalizeWritingFields(&next); err != nil {
		return err
	}
	return writeSettings(next)
}

func (s *TersyService) ListModels(input ConnectionInput) ([]string, error) {
	endpoint, apiKey, err := resolveConnection(input)
	if err != nil {
		return nil, err
	}
	return fetchModelIDs(endpoint, apiKey)
}

func fetchModelIDs(endpoint, apiKey string) ([]string, error) {
	ok, body, err := doJSON(http.MethodGet, modelsURL(endpoint), apiKey, nil)
	if err != nil {
		return nil, networkError(err)
	}
	if !ok {
		return nil, errors.New(apiErrorMessage(body, "The provider rejected the model list request."))
	}

	ids := extractModelIDs(body)
	if len(ids) == 0 {
		return nil, errors.New("The provider returned no models.")
	}
	return ids, nil
}

func (s *TersyService) TestConnection(input ConnectionInput) (TestResult, error) {
	endpoint, apiKey, err := resolveConnection(input)
	if err != nil {
		return TestResult{}, err
	}

	model := strings.TrimSpace(input.Model)
	if model == "" {
		if _, err := fetchModelIDs(endpoint, apiKey); err != nil {
			return TestResult{OK: false, Message: err.Error()}, nil
		}
		return TestResult{
			OK:      true,
			Message: "Connected successfully. Pick a model from the list.",
		}, nil
	}

	ok, body, err := doJSON(http.MethodPost, chatCompletionsURL(endpoint), apiKey, map[string]any{
		"model":      model,
		"messages":   []map[string]any{{"role": "user", "content": "ping"}},
		"max_tokens": 1,
	})
	if err != nil {
		return TestResult{}, networkError(err)
	}

	if ok {
		return TestResult{
			OK:      true,
			Message: fmt.Sprintf("Connected successfully. %q responded.", model),
		}, nil
	}
	return TestResult{
		OK:      false,
		Message: apiErrorMessage(body, "The provider rejected this request."),
	}, nil
}

func (s *TersyService) Generate(request GenerateRequest) (GenerateResult, error) {
	settings := readSettings()
	if strings.TrimSpace(settings.Endpoint) == "" ||
		strings.TrimSpace(settings.Model) == "" {
		return GenerateResult{}, errors.New("API connection is not configured.")
	}

	system, userPrefix := buildPrompt(request.Mode, request.Tone, settings)
	userContent := userPrefix + "\n\n" + request.Input

	ok, body, err := doJSON(http.MethodPost, chatCompletionsURL(settings.Endpoint), strings.TrimSpace(settings.APIKey), map[string]any{
		"model": strings.TrimSpace(settings.Model),
		"messages": []map[string]any{
			{"role": "system", "content": system},
			{"role": "user", "content": userContent},
		},
		"temperature": 0.2,
	})
	if err != nil {
		return GenerateResult{}, networkError(err)
	}

	if ok {
		if output, found := asString(valueAt(body, "choices", "0", "message", "content")); found {
			return GenerateResult{
				OK:     true,
				Output: output,
				Meta:   buildMeta(body, settings),
			}, nil
		}
	}

	return GenerateResult{
		OK:      false,
		Message: apiErrorMessage(body, "Something went wrong."),
	}, nil
}

func resolveConnection(input ConnectionInput) (string, string, error) {
	stored := readSettings()

	endpoint := strings.TrimSpace(input.Endpoint)
	if endpoint == "" {
		endpoint = strings.TrimSpace(stored.Endpoint)
	}
	apiKey := strings.TrimSpace(input.APIKey)
	if apiKey == "" {
		apiKey = strings.TrimSpace(stored.APIKey)
	}

	if endpoint == "" {
		return "", "", errors.New("Endpoint URL is not set.")
	}

	return endpoint, apiKey, nil
}
