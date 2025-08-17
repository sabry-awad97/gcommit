package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ollama/ollama/api"
)

// OllamaClient handles AI operations using Ollama
type OllamaClient struct {
	client *api.Client
	model  string
}

// NewOllama creates a new Ollama AI client
func NewOllama(baseURL, model string) *OllamaClient {
	// Create Ollama client using the official API
	client, err := api.ClientFromEnvironment()
	if err != nil {
		// Fallback to default client if environment setup fails
		client = api.NewClient(nil, nil)
	}

	return &OllamaClient{
		client: client,
		model:  model, // Can be empty, will be set later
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

	// Disable thinking for cleaner commit messages
	thinkValue := &api.ThinkValue{Value: false}

	req := &api.GenerateRequest{
		Model:  c.model,
		Prompt: prompt,
		Think:  thinkValue,
	}

	ctx := context.Background()
	var fullResponse strings.Builder

	err := c.client.Generate(ctx, req, func(resp api.GenerateResponse) error {
		if resp.Response != "" {
			fullResponse.WriteString(resp.Response)
		}
		return nil
	})

	if err != nil {
		return "", fmt.Errorf("failed to generate with Ollama: %w", err)
	}

	result := strings.TrimSpace(fullResponse.String())
	if result == "" {
		return "", fmt.Errorf("empty commit message generated")
	}

	return result, nil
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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := c.client.Heartbeat(ctx)
	if err != nil {
		return fmt.Errorf("ollama is not accessible: %w", err)
	}

	return nil
}

// ListModels returns available models from Ollama
func (c *OllamaClient) ListModels() ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := c.client.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get models: %w", err)
	}

	models := make([]string, len(resp.Models))
	for i, model := range resp.Models {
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

	req := &api.GenerateRequest{
		Model:  c.model,
		Prompt: prompt,
	}

	ctx := context.Background()
	var fullResponse strings.Builder

	err := c.client.Generate(ctx, req, func(resp api.GenerateResponse) error {
		fullResponse.WriteString(resp.Response)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to generate with Ollama: %w", err)
	}

	responseText := strings.TrimSpace(fullResponse.String())
	if responseText == "" {
		return nil, fmt.Errorf("empty branch suggestions generated")
	}

	// Parse JSON response
	suggestions, err := parseBranchSuggestions(responseText)
	if err != nil {
		return nil, fmt.Errorf("failed to parse branch suggestions: %w", err)
	}

	return suggestions, nil
}

// GenerateMergeMessage generates an intelligent merge commit message using Ollama
func (c *OllamaClient) GenerateMergeMessage(sourceBranch, targetBranch string, changedFiles []string, commitsAhead int) (string, error) {
	if c.model == "" {
		return "", fmt.Errorf("no model selected. Please select a model first")
	}

	prompt := fmt.Sprintf(`You are an expert Git workflow assistant. Generate a clear and informative merge commit message for the following merge operation.

MERGE DETAILS:
Source Branch: %s
Target Branch: %s
Commits Being Merged: %d
Changed Files: %d

CHANGED FILES:
%s

REQUIREMENTS:
1. Follow conventional commit format if applicable
2. Be concise but descriptive (50-72 characters for subject line)
3. Include the feature/branch name context
4. Mention key changes or functionality being merged
5. Use present tense ("Merge" not "Merged")

EXAMPLES:
- "Merge feature/user-authentication into main"
- "Merge bugfix/login-timeout into develop"
- "feat: merge user authentication system from feature/auth"

Generate a merge commit message now:`, sourceBranch, targetBranch, commitsAhead, len(changedFiles), strings.Join(changedFiles, "\n"))

	req := &api.GenerateRequest{
		Model:  c.model,
		Prompt: prompt,
	}

	ctx := context.Background()
	var fullResponse strings.Builder

	err := c.client.Generate(ctx, req, func(resp api.GenerateResponse) error {
		fullResponse.WriteString(resp.Response)
		return nil
	})

	if err != nil {
		// Fallback to simple merge message on error
		return fmt.Sprintf("Merge %s into %s", sourceBranch, targetBranch), nil
	}

	mergeMessage := strings.TrimSpace(fullResponse.String())
	if mergeMessage == "" {
		// Fallback to simple merge message
		return fmt.Sprintf("Merge %s into %s", sourceBranch, targetBranch), nil
	}

	// Ensure it starts with "Merge" if it doesn't already
	if !strings.HasPrefix(strings.ToLower(mergeMessage), "merge") &&
		!strings.Contains(strings.ToLower(mergeMessage), "feat:") &&
		!strings.Contains(strings.ToLower(mergeMessage), "fix:") {
		mergeMessage = fmt.Sprintf("Merge %s into %s\n\n%s", sourceBranch, targetBranch, mergeMessage)
	}

	return mergeMessage, nil
}

// StreamCommitMessage generates a commit message with real-time streaming
func (c *OllamaClient) StreamCommitMessage(prompt string) (<-chan StreamChunk, error) {
	if c.model == "" {
		ch := make(chan StreamChunk, 1)
		ch <- StreamChunk{
			Content:    "",
			IsComplete: true,
			Error:      fmt.Errorf("no model selected. Please select a model first"),
		}
		close(ch)
		return ch, nil
	}

	ch := make(chan StreamChunk, 10)

	go func() {
		defer close(ch)

		// Use official Ollama API for streaming
		// Disable thinking for cleaner commit messages
		thinkValue := &api.ThinkValue{Value: false}

		req := &api.GenerateRequest{
			Model:  c.model,
			Prompt: prompt,
			Think:  thinkValue,
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		var fullResponse strings.Builder

		err := c.client.Generate(ctx, req, func(resp api.GenerateResponse) error {
			// Check for context cancellation
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			if resp.Response != "" {
				// Only add to full response and send if there's actual content
				if resp.Response != "" {
					fullResponse.WriteString(resp.Response)

					select {
					case ch <- StreamChunk{
						Content:    resp.Response,
						IsComplete: resp.Done,
						Error:      nil,
					}:
					case <-ctx.Done():
						return ctx.Err()
					}
				}
			}

			return nil
		})

		if err != nil {
			select {
			case ch <- StreamChunk{
				Content:    "",
				IsComplete: true,
				Error:      fmt.Errorf("failed to generate with Ollama: %w", err),
			}:
			case <-ctx.Done():
				// Context cancelled, don't send error
			}
		}
	}()

	return ch, nil
}

// StreamBranchSuggestions generates branch suggestions with real-time streaming
func (c *OllamaClient) StreamBranchSuggestions(commitMessage string, changedFiles []string, currentBranch string) (<-chan StreamChunk, error) {
	if c.model == "" {
		ch := make(chan StreamChunk, 1)
		ch <- StreamChunk{
			Content:    "",
			IsComplete: true,
			Error:      fmt.Errorf("no model selected. Please select a model first"),
		}
		close(ch)
		return ch, nil
	}

	ch := make(chan StreamChunk, 10)

	go func() {
		defer close(ch)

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

		// Use official Ollama API for branch suggestions
		req := &api.GenerateRequest{
			Model:  c.model,
			Prompt: prompt,
		}

		ctx := context.Background()
		var fullResponse strings.Builder

		err := c.client.Generate(ctx, req, func(resp api.GenerateResponse) error {
			fullResponse.WriteString(resp.Response)

			// Send streaming chunks for UI effect
			ch <- StreamChunk{
				Content:    resp.Response,
				IsComplete: resp.Done,
				Error:      nil,
			}

			return nil
		})

		if err != nil {
			ch <- StreamChunk{
				Content:    "",
				IsComplete: true,
				Error:      fmt.Errorf("failed to generate with Ollama: %w", err),
			}
		}
	}()

	return ch, nil
}

// StreamMergeMessage generates merge messages with real-time streaming
func (c *OllamaClient) StreamMergeMessage(sourceBranch, targetBranch string, changedFiles []string, commitsAhead int) (<-chan StreamChunk, error) {
	if c.model == "" {
		ch := make(chan StreamChunk, 1)
		ch <- StreamChunk{
			Content:    "",
			IsComplete: true,
			Error:      fmt.Errorf("no model selected. Please select a model first"),
		}
		close(ch)
		return ch, nil
	}

	ch := make(chan StreamChunk, 10)

	go func() {
		defer close(ch)

		prompt := fmt.Sprintf(`You are an expert Git workflow assistant. Generate a clear and informative merge commit message for the following merge operation.

MERGE DETAILS:
Source Branch: %s
Target Branch: %s
Commits Being Merged: %d
Changed Files: %d

CHANGED FILES:
%s

REQUIREMENTS:
1. Follow conventional commit format if applicable
2. Be concise but descriptive (50-72 characters for subject line)
3. Include the feature/branch name context
4. Mention key changes or functionality being merged
5. Use present tense ("Merge" not "Merged")

EXAMPLES:
- "Merge feature/user-authentication into main"
- "Merge bugfix/login-timeout into develop"
- "feat: merge user authentication system from feature/auth"

Generate a merge commit message now:`, sourceBranch, targetBranch, commitsAhead, len(changedFiles), strings.Join(changedFiles, "\n"))

		// Use official Ollama API for streaming merge messages
		req := &api.GenerateRequest{
			Model:  c.model,
			Prompt: prompt,
		}

		ctx := context.Background()
		var fullResponse strings.Builder

		err := c.client.Generate(ctx, req, func(resp api.GenerateResponse) error {
			fullResponse.WriteString(resp.Response)

			// For the final chunk, process the merge message
			if resp.Done {
				mergeMessage := strings.TrimSpace(fullResponse.String())

				// Ensure it starts with "Merge" if it doesn't already
				if !strings.HasPrefix(strings.ToLower(mergeMessage), "merge") &&
					!strings.Contains(strings.ToLower(mergeMessage), "feat:") &&
					!strings.Contains(strings.ToLower(mergeMessage), "fix:") {
					mergeMessage = fmt.Sprintf("Merge %s into %s\n\n%s", sourceBranch, targetBranch, mergeMessage)
				}

				ch <- StreamChunk{
					Content:    mergeMessage,
					IsComplete: true,
					Error:      nil,
				}
			} else {
				ch <- StreamChunk{
					Content:    resp.Response,
					IsComplete: false,
					Error:      nil,
				}
			}

			return nil
		})

		if err != nil {
			ch <- StreamChunk{
				Content:    "",
				IsComplete: true,
				Error:      fmt.Errorf("failed to generate with Ollama: %w", err),
			}
		}
	}()

	return ch, nil
}
