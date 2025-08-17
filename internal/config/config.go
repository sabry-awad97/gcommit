package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config represents the application configuration
type Config struct {
	UserName  string `json:"user_name"`
	UserEmail string `json:"user_email"`

	// AI provider configuration
	GeminiAPIKey string `json:"gemini_api_key,omitempty"` // Gemini API key
	OllamaURL    string `json:"ollama_url,omitempty"`     // Ollama base URL

	// UI configuration
	EnableStreaming bool `json:"enable_streaming"` // Enable real-time streaming for AI responses
}

// Manager handles configuration operations
type Manager struct {
	configPath string
}

// New creates a new config manager
func New() *Manager {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		// Fallback to current directory if home dir is not available
		homeDir = "."
	}

	configPath := filepath.Join(homeDir, ".gcommit")
	return &Manager{
		configPath: configPath,
	}
}

// Load loads the configuration from the config file
func (m *Manager) Load() (*Config, error) {
	config := &Config{}

	// Check if config file exists
	if _, err := os.Stat(m.configPath); os.IsNotExist(err) {
		// Return empty config if file doesn't exist
		return config, nil
	}

	// Read config file
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse JSON
	if err := json.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return config, nil
}

// Save saves the configuration to the config file
func (m *Manager) Save(config *Config) error {
	// Create config directory if it doesn't exist
	configDir := filepath.Dir(m.configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Marshal config to JSON
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Write to file with restricted permissions (only owner can read/write)
	if err := os.WriteFile(m.configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// SetUserInfo sets the user name and email in the config
func (m *Manager) SetUserInfo(name, email string) error {
	config, err := m.Load()
	if err != nil {
		return err
	}

	config.UserName = name
	config.UserEmail = email
	return m.Save(config)
}

// GetUserInfo gets the user name and email from the config
func (m *Manager) GetUserInfo() (string, string, error) {
	config, err := m.Load()
	if err != nil {
		return "", "", err
	}

	return config.UserName, config.UserEmail, nil
}

// GetConfigPath returns the path to the config file
func (m *Manager) GetConfigPath() string {
	return m.configPath
}

// ConfigExists checks if the config file exists
func (m *Manager) ConfigExists() bool {
	_, err := os.Stat(m.configPath)
	return !os.IsNotExist(err)
}

// DeleteConfig deletes the config file
func (m *Manager) DeleteConfig() error {
	if !m.ConfigExists() {
		return nil // Nothing to delete
	}

	if err := os.Remove(m.configPath); err != nil {
		return fmt.Errorf("failed to delete config file: %w", err)
	}

	return nil
}

// SetGeminiAPIKey sets the Gemini API key
func (m *Manager) SetGeminiAPIKey(apiKey string) error {
	config, err := m.Load()
	if err != nil {
		return err
	}

	config.GeminiAPIKey = apiKey
	return m.Save(config)
}

// GetGeminiAPIKey gets the Gemini API key
func (m *Manager) GetGeminiAPIKey() (string, error) {
	config, err := m.Load()
	if err != nil {
		return "", err
	}

	return config.GeminiAPIKey, nil
}

// SetOllamaURL sets the Ollama URL configuration
func (m *Manager) SetOllamaURL(url string) error {
	config, err := m.Load()
	if err != nil {
		return err
	}

	config.OllamaURL = url
	return m.Save(config)
}

// GetOllamaURL gets the Ollama URL configuration
func (m *Manager) GetOllamaURL() (string, error) {
	config, err := m.Load()
	if err != nil {
		return "", err
	}

	url := config.OllamaURL
	if url == "" {
		url = "http://localhost:11434" // Default
	}

	return url, nil
}

// SetEnableStreaming sets the streaming configuration
func (m *Manager) SetEnableStreaming(enabled bool) error {
	config, err := m.Load()
	if err != nil {
		return err
	}

	config.EnableStreaming = enabled
	return m.Save(config)
}

// GetEnableStreaming gets the streaming configuration
func (m *Manager) GetEnableStreaming() (bool, error) {
	config, err := m.Load()
	if err != nil {
		return false, err
	}

	return config.EnableStreaming, nil
}
