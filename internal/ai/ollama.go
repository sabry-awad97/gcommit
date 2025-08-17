package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OllamaClient handles AI operations using Ollama
type OllamaClient struct {
	baseURL string
	model   string
	client  *http.Client
}

// OllamaRequest represents the request structure for Ollama API
type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// OllamaResponse represents the response structure from Ollama API
type OllamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
	Error    string `json:"error,omitempty"`
}

// NewOllama creates a new Ollama AI client
func NewOllama(baseURL, model string) *OllamaClient {
	if baseURL == "" {
		baseURL = "http://localhost:11434" // Default Ollama URL
	}

	return &OllamaClient{
		baseURL: baseURL,
		model:   model, // Can be empty, will be set later
		client: &http.Client{
			Timeout: 300 * time.Second, // 5 minutes - Ollama can be very slow for large models
		},
	}
}

// SetModel sets the model for the Ollama client
func (c *OllamaClient) SetModel(model string) {
	c.model = model
}

// GenerateCommitMessage generates a commit message based on the git diff
func (c *OllamaClient) GenerateCommitMessage(prompt string) (string, error) {
	if c.model == "" {
		return "", fmt.Errorf("no model selected. Please select a model first")
	}

	request := OllamaRequest{
		Model:  c.model,
		Prompt: prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.client.Post(
		c.baseURL+"/api/generate",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		if strings.Contains(err.Error(), "context deadline exceeded") {
			return "", fmt.Errorf("ollama request timed out after 5 minutes. This can happen with large models or slow hardware. Try:\n  1. Use a smaller/faster model: ollama pull llama3.2:1b\n  2. Ensure Ollama has enough resources\n  3. Check if Ollama is responding: curl %s/api/tags", c.baseURL)
		}
		if strings.Contains(err.Error(), "connection refused") {
			return "", fmt.Errorf("cannot connect to Ollama at %s. Make sure Ollama is running:\n  ollama serve", c.baseURL)
		}
		return "", fmt.Errorf("failed to make request to Ollama at %s: %w\n\nTroubleshooting:\n  1. Check if Ollama is running: ollama serve\n  2. Verify the URL is correct: %s\n  3. Try a different model if the current one is slow", c.baseURL, err, c.baseURL)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama API error (status %d): %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var response OllamaResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if response.Error != "" {
		return "", fmt.Errorf("ollama error: %s", response.Error)
	}

	if response.Response == "" {
		return "", fmt.Errorf("empty commit message generated")
	}

	// Clean up the commit message
	commitMessage := cleanCommitMessage(response.Response)

	return commitMessage, nil
}

// GenerateCommitMessageWithContext generates a commit message with additional context
func (c *OllamaClient) GenerateCommitMessageWithContext(prompt string, context CommitContext) (string, error) {
	enhancedPrompt := fmt.Sprintf(`%s

Additional Context:
- Repository: %s
- Branch: %s
- Files changed: %d
- Lines added: %d
- Lines removed: %d

%s`, prompt, context.RepoName, context.Branch, context.FilesChanged, context.LinesAdded, context.LinesRemoved, context.AdditionalInfo)

	return c.GenerateCommitMessage(enhancedPrompt)
}

// IsAvailable checks if Ollama is running and accessible
func (c *OllamaClient) IsAvailable() error {
	// Use a shorter timeout for availability checks
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(c.baseURL + "/api/tags")
	if err != nil {
		if strings.Contains(err.Error(), "connection refused") {
			return fmt.Errorf("ollama is not running. Start it with: ollama serve")
		}
		if strings.Contains(err.Error(), "context deadline exceeded") {
			return fmt.Errorf("ollama at %s is not responding (timeout after 10s)", c.baseURL)
		}
		return fmt.Errorf("ollama is not accessible at %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama API returned status %d", resp.StatusCode)
	}

	return nil
}

// ListModels returns available models from Ollama
func (c *OllamaClient) ListModels() ([]string, error) {
	// Use a shorter timeout for listing models
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(c.baseURL + "/api/tags")
	if err != nil {
		return nil, fmt.Errorf("failed to get models: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var response struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	models := make([]string, len(response.Models))
	for i, model := range response.Models {
		models[i] = model.Name
	}

	return models, nil
}

// SuggestBranchNames generates intelligent branch name suggestions using Ollama
func (c *OllamaClient) SuggestBranchNames(commitMessage string, changedFiles []string, currentBranch string) ([]BranchSuggestion, error) {
	if c.model == "" {
		return nil, fmt.Errorf("no model selected. Please select a model first")
	}

	prompt := fmt.Sprintf(`You are an expert Git workflow assistant. Analyze the following commit information and suggest 3-5 meaningful branch names.

COMMIT MESSAGE:
%s

CHANGED FILES:
%s

CURRENT BRANCH: %s

REQUIREMENTS:
1. Follow conventional branch naming patterns (feature/, bugfix/, hotfix/, docs/, etc.)
2. Use kebab-case formatting (lowercase with hyphens)
3. Keep names concise but descriptive (max 50 characters)
4. Extract key concepts from commit message and file paths
5. Assign confidence scores (1-10) based on relevance

RESPONSE FORMAT (JSON):
{
  "suggestions": [
    {
      "name": "feature/user-authentication",
      "type": "feature",
      "description": "Implements user authentication system",
      "confidence": 9
    }
  ]
}

Generate suggestions now:`, commitMessage, strings.Join(changedFiles, "\n"), currentBranch)

	request := OllamaRequest{
		Model:  c.model,
		Prompt: prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.client.Post(
		c.baseURL+"/api/generate",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		if strings.Contains(err.Error(), "context deadline exceeded") {
			return nil, fmt.Errorf("ollama request timed out after 5 minutes. This can happen with large models or slow hardware. Try:\n  1. Use a smaller/faster model: ollama pull llama3.2:1b\n  2. Ensure Ollama has enough resources\n  3. Check if Ollama is responding: curl %s/api/tags", c.baseURL)
		}
		return nil, fmt.Errorf("failed to make request to Ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama API error (status %d): %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var response OllamaResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if response.Error != "" {
		return nil, fmt.Errorf("ollama error: %s", response.Error)
	}

	if response.Response == "" {
		return nil, fmt.Errorf("empty branch suggestions generated")
	}

	// Parse JSON response
	suggestions, err := parseBranchSuggestions(response.Response)
	if err != nil {
		return nil, fmt.Errorf("failed to parse branch suggestions: %w", err)
	}

	return suggestions, nil
}
