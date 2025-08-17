package ai

import (
	"context"
	"fmt"
	"log"
	"strings"

	"google.golang.org/genai"
)

// Provider represents an AI provider interface
type Provider interface {
	GenerateCommitMessage(prompt string) (string, error)
	GenerateCommitMessageWithContext(prompt string, context CommitContext) (string, error)
	SuggestBranchNames(commitMessage string, changedFiles []string, currentBranch string) ([]BranchSuggestion, error)
}

// BranchSuggestion represents a suggested branch name with metadata
type BranchSuggestion struct {
	Name        string `json:"name"`
	Type        string `json:"type"` // feature, bugfix, hotfix, docs, etc.
	Description string `json:"description"`
	Confidence  int    `json:"confidence"` // 1-10 confidence score
}

// CommitContext provides additional context for commit message generation
type CommitContext struct {
	RepoName       string
	Branch         string
	FilesChanged   int
	LinesAdded     int
	LinesRemoved   int
	AdditionalInfo string
}

// GeminiClient handles AI operations using Google Gemini
type GeminiClient struct {
	client *genai.Client
}

// NewGemini creates a new Gemini AI client
func NewGemini(apiKey string) *GeminiClient {
	ctx := context.Background()

	// Set the API key in the context or environment
	// The official SDK expects GEMINI_API_KEY environment variable
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: apiKey,
	})
	if err != nil {
		log.Fatal(err)
	}

	return &GeminiClient{
		client: client,
	}
}

// GenerateCommitMessage generates a commit message based on the git diff
func (c *GeminiClient) GenerateCommitMessage(prompt string) (string, error) {
	ctx := context.Background()

	result, err := c.client.Models.GenerateContent(
		ctx,
		"gemini-2.5-flash",
		genai.Text(prompt),
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate content: %w", err)
	}

	commitMessage := result.Text()
	if commitMessage == "" {
		return "", fmt.Errorf("empty commit message generated")
	}

	// Clean up the commit message
	commitMessage = cleanCommitMessage(commitMessage)

	return commitMessage, nil
}

// GenerateCommitMessageWithContext generates a commit message with additional context
func (c *GeminiClient) GenerateCommitMessageWithContext(prompt string, context CommitContext) (string, error) {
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

// cleanCommitMessage cleans up the generated commit message
func cleanCommitMessage(message string) string {
	// Remove any markdown formatting
	message = strings.ReplaceAll(message, "```", "")
	message = strings.ReplaceAll(message, "`", "")

	// Remove common prefixes that AI might add
	prefixes := []string{
		"Commit message:",
		"Commit:",
		"Message:",
		"Git commit:",
		"Here's a commit message:",
		"Here is a commit message:",
	}

	for _, prefix := range prefixes {
		if strings.HasPrefix(strings.ToLower(message), strings.ToLower(prefix)) {
			message = strings.TrimSpace(message[len(prefix):])
		}
	}

	// Remove quotes if the entire message is quoted
	message = strings.Trim(message, "\"'")

	// Ensure the message doesn't end with a period (conventional commits shouldn't)
	if strings.HasSuffix(message, ".") && !strings.Contains(message, "\n") {
		message = strings.TrimSuffix(message, ".")
	}

	// Limit to reasonable length (50 chars for subject line is ideal)
	lines := strings.Split(message, "\n")
	if len(lines) > 0 && len(lines[0]) > 72 {
		// If subject line is too long, try to truncate at word boundary
		subject := lines[0]
		if len(subject) > 50 {
			words := strings.Fields(subject)
			var truncated strings.Builder
			for _, word := range words {
				if truncated.Len()+len(word)+1 > 50 {
					break
				}
				if truncated.Len() > 0 {
					truncated.WriteString(" ")
				}
				truncated.WriteString(word)
			}
			if truncated.Len() > 0 {
				lines[0] = truncated.String()
				message = strings.Join(lines, "\n")
			}
		}
	}

	return strings.TrimSpace(message)
}

// SuggestBranchNames generates intelligent branch name suggestions using Gemini AI
func (c *GeminiClient) SuggestBranchNames(commitMessage string, changedFiles []string, currentBranch string) ([]BranchSuggestion, error) {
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
	ctx := context.Background()

	result, err := c.client.Models.GenerateContent(
		ctx,
		"gemini-2.5-flash",
		genai.Text(prompt),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate branch suggestions: %w", err)
	}

	response := result.Text()

	// Parse JSON response
	suggestions, err := parseBranchSuggestions(response)
	if err != nil {
		return nil, fmt.Errorf("failed to parse branch suggestions: %w", err)
	}

	return suggestions, nil
}
