package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"google.golang.org/genai"
)

// StreamChunk represents a chunk of streaming data
type StreamChunk struct {
	Content    string
	IsComplete bool
	Error      error
}

// Provider represents an AI provider interface
type Provider interface {
	GenerateCommitMessage(prompt string) (string, error)
	GenerateCommitMessageWithContext(prompt string, context CommitContext) (string, error)
	SuggestBranchNames(commitMessage string, changedFiles []string, currentBranch string) ([]BranchSuggestion, error)
	GenerateMergeMessage(sourceBranch, targetBranch string, changedFiles []string, commitsAhead int) (string, error)

	// Streaming methods
	StreamCommitMessage(prompt string) (<-chan StreamChunk, error)
	StreamBranchSuggestions(commitMessage string, changedFiles []string, currentBranch string) (<-chan StreamChunk, error)
	StreamMergeMessage(sourceBranch, targetBranch string, changedFiles []string, commitsAhead int) (<-chan StreamChunk, error)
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

// GenerateMergeMessage generates an intelligent merge commit message using Gemini AI
func (c *GeminiClient) GenerateMergeMessage(sourceBranch, targetBranch string, changedFiles []string, commitsAhead int) (string, error) {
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

	ctx := context.Background()
	result, err := c.client.Models.GenerateContent(
		ctx,
		"gemini-2.5-flash",
		genai.Text(prompt),
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate merge message: %w", err)
	}

	response := result.Text()

	// Clean up the response
	mergeMessage := cleanCommitMessage(response)

	// Ensure it starts with "Merge" if it doesn't already
	if !strings.HasPrefix(strings.ToLower(mergeMessage), "merge") &&
		!strings.Contains(strings.ToLower(mergeMessage), "feat:") &&
		!strings.Contains(strings.ToLower(mergeMessage), "fix:") {
		mergeMessage = fmt.Sprintf("Merge %s into %s\n\n%s", sourceBranch, targetBranch, mergeMessage)
	}

	return mergeMessage, nil
}

// ParseBranchSuggestions parses JSON response from streaming to extract branch suggestions
func ParseBranchSuggestions(jsonResponse string) ([]BranchSuggestion, error) {
	// Clean up the JSON response
	jsonResponse = strings.TrimSpace(jsonResponse)

	// Find JSON content between { and }
	start := strings.Index(jsonResponse, "{")
	end := strings.LastIndex(jsonResponse, "}")

	if start == -1 || end == -1 || start >= end {
		return nil, fmt.Errorf("no valid JSON found in response")
	}

	jsonContent := jsonResponse[start : end+1]

	var response struct {
		Suggestions []BranchSuggestion `json:"suggestions"`
	}

	if err := json.Unmarshal([]byte(jsonContent), &response); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return response.Suggestions, nil
}

// StreamCommitMessage generates a commit message with real-time streaming
func (c *GeminiClient) StreamCommitMessage(prompt string) (<-chan StreamChunk, error) {
	ch := make(chan StreamChunk, 10)

	go func() {
		defer close(ch)

		ctx := context.Background()

		// Use real Gemini streaming API
		stream := c.client.Models.GenerateContentStream(
			ctx,
			"gemini-2.5-flash",
			genai.Text(prompt),
			nil,
		)

		var fullResponse strings.Builder

		var isLastChunk bool
		for chunk, err := range stream {
			if err != nil {
				ch <- StreamChunk{
					Content:    "",
					IsComplete: true,
					Error:      fmt.Errorf("streaming error: %w", err),
				}
				return
			}

			// Extract text from the chunk
			if len(chunk.Candidates) > 0 && len(chunk.Candidates[0].Content.Parts) > 0 {
				part := chunk.Candidates[0].Content.Parts[0]
				chunkText := part.Text
				fullResponse.WriteString(chunkText)

				// Check if this is the last chunk (when FinishReason is set)
				isLastChunk = chunk.Candidates[0].FinishReason == genai.FinishReasonStop ||
					chunk.Candidates[0].FinishReason == genai.FinishReasonMaxTokens ||
					chunk.Candidates[0].FinishReason == genai.FinishReasonSafety ||
					chunk.Candidates[0].FinishReason == genai.FinishReasonRecitation

				ch <- StreamChunk{
					Content:    chunkText,
					IsComplete: isLastChunk,
					Error:      nil,
				}
			}
		}
	}()

	return ch, nil
}

// StreamBranchSuggestions generates branch suggestions with real-time streaming
func (c *GeminiClient) StreamBranchSuggestions(commitMessage string, changedFiles []string, currentBranch string) (<-chan StreamChunk, error) {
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

		ctx := context.Background()

		// Use real Gemini streaming API for branch suggestions
		stream := c.client.Models.GenerateContentStream(
			ctx,
			"gemini-2.5-flash",
			genai.Text(prompt),
			nil,
		)

		var fullResponse strings.Builder

		for chunk, err := range stream {
			if err != nil {
				ch <- StreamChunk{
					Content:    "",
					IsComplete: true,
					Error:      fmt.Errorf("streaming error: %w", err),
				}
				return
			}

			// Extract text from the chunk
			if len(chunk.Candidates) > 0 && len(chunk.Candidates[0].Content.Parts) > 0 {
				part := chunk.Candidates[0].Content.Parts[0]
				chunkText := part.Text
				fullResponse.WriteString(chunkText)

				// Check if this is the last chunk
				isLastChunk := chunk.Candidates[0].FinishReason == genai.FinishReasonStop ||
					chunk.Candidates[0].FinishReason == genai.FinishReasonMaxTokens ||
					chunk.Candidates[0].FinishReason == genai.FinishReasonSafety ||
					chunk.Candidates[0].FinishReason == genai.FinishReasonRecitation

				ch <- StreamChunk{
					Content:    chunkText,
					IsComplete: isLastChunk,
					Error:      nil,
				}
			}
		}
	}()

	return ch, nil
}

// StreamMergeMessage generates merge messages with real-time streaming
func (c *GeminiClient) StreamMergeMessage(sourceBranch, targetBranch string, changedFiles []string, commitsAhead int) (<-chan StreamChunk, error) {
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

		ctx := context.Background()

		// Use real Gemini streaming API for merge messages
		stream := c.client.Models.GenerateContentStream(
			ctx,
			"gemini-2.5-flash",
			genai.Text(prompt),
			nil,
		)

		var fullResponse strings.Builder

		for chunk, err := range stream {
			if err != nil {
				ch <- StreamChunk{
					Content:    "",
					IsComplete: true,
					Error:      fmt.Errorf("streaming error: %w", err),
				}
				return
			}

			// Extract text from the chunk
			if len(chunk.Candidates) > 0 && len(chunk.Candidates[0].Content.Parts) > 0 {
				part := chunk.Candidates[0].Content.Parts[0]
				chunkText := part.Text
				fullResponse.WriteString(chunkText)

				// Check if this is the last chunk
				isLastChunk := chunk.Candidates[0].FinishReason == genai.FinishReasonStop ||
					chunk.Candidates[0].FinishReason == genai.FinishReasonMaxTokens ||
					chunk.Candidates[0].FinishReason == genai.FinishReasonSafety ||
					chunk.Candidates[0].FinishReason == genai.FinishReasonRecitation

				if isLastChunk {
					// Process final response
					mergeMessage := cleanCommitMessage(fullResponse.String())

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
						Content:    chunkText,
						IsComplete: false,
						Error:      nil,
					}
				}
			}
		}
	}()

	return ch, nil
}
