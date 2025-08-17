package ai

import (
	"fmt"
	"strings"
)

// ProviderType represents the type of AI provider
type ProviderType string

const (
	ProviderGemini ProviderType = "gemini"
	ProviderOllama ProviderType = "ollama"
)

// Config holds configuration for AI providers
type Config struct {
	Provider  ProviderType `json:"provider"`
	GeminiKey string       `json:"gemini_key,omitempty"`
	OllamaURL string       `json:"ollama_url,omitempty"`
}

// NewProvider creates a new AI provider based on the configuration
func NewProvider(config Config) (Provider, error) {
	switch config.Provider {
	case ProviderGemini:
		if config.GeminiKey == "" {
			return nil, fmt.Errorf("gemini api key is required")
		}
		return NewGemini(config.GeminiKey), nil

	case ProviderOllama:
		client := NewOllama(config.OllamaURL, "")

		// Check if Ollama is available
		if err := client.IsAvailable(); err != nil {
			return nil, fmt.Errorf("ollama is not available: %w", err)
		}

		return client, nil

	default:
		return nil, fmt.Errorf("unsupported AI provider: %s", config.Provider)
	}
}

// ParseProviderType parses a string into a ProviderType
func ParseProviderType(s string) (ProviderType, error) {
	switch strings.ToLower(s) {
	case "gemini":
		return ProviderGemini, nil
	case "ollama":
		return ProviderOllama, nil
	default:
		return "", fmt.Errorf("unknown provider type: %s", s)
	}
}

// String returns the string representation of ProviderType
func (p ProviderType) String() string {
	return string(p)
}

// GetDefaultConfig returns a default configuration for the specified provider
func GetDefaultConfig(provider ProviderType) Config {
	switch provider {
	case ProviderGemini:
		return Config{
			Provider: ProviderGemini,
		}
	case ProviderOllama:
		return Config{
			Provider:  ProviderOllama,
			OllamaURL: "http://localhost:11434",
		}
	default:
		return Config{
			Provider: ProviderGemini, // Default to Gemini
		}
	}
}
