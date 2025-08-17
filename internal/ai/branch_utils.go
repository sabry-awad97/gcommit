package ai

import (
	"encoding/json"
	"regexp"
	"strings"
)

// BranchSuggestionsResponse represents the JSON response structure
type BranchSuggestionsResponse struct {
	Suggestions []BranchSuggestion `json:"suggestions"`
}

// parseBranchSuggestions parses JSON response and extracts branch suggestions
func parseBranchSuggestions(response string) ([]BranchSuggestion, error) {
	// Clean up the response - remove markdown code blocks if present
	response = strings.TrimSpace(response)
	response = strings.TrimPrefix(response, "```json")
	response = strings.TrimPrefix(response, "```")
	response = strings.TrimSuffix(response, "```")
	response = strings.TrimSpace(response)

	var suggestionsResp BranchSuggestionsResponse
	if err := json.Unmarshal([]byte(response), &suggestionsResp); err != nil {
		return nil, err
	}

	// Validate and clean up suggestions
	var validSuggestions []BranchSuggestion
	for _, suggestion := range suggestionsResp.Suggestions {
		if suggestion.Name != "" {
			// Clean up branch name
			suggestion.Name = cleanBranchName(suggestion.Name)
			
			// Ensure confidence is in valid range
			if suggestion.Confidence < 1 {
				suggestion.Confidence = 1
			} else if suggestion.Confidence > 10 {
				suggestion.Confidence = 10
			}
			
			validSuggestions = append(validSuggestions, suggestion)
		}
	}

	return validSuggestions, nil
}

// cleanBranchName ensures branch name follows Git naming conventions
func cleanBranchName(name string) string {
	// Convert to lowercase
	name = strings.ToLower(name)
	
	// Replace spaces and underscores with hyphens
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, "_", "-")
	
	// Remove special characters except hyphens and slashes
	reg := regexp.MustCompile(`[^a-z0-9\-/]`)
	name = reg.ReplaceAllString(name, "")
	
	// Remove multiple consecutive hyphens
	reg = regexp.MustCompile(`-+`)
	name = reg.ReplaceAllString(name, "-")
	
	// Remove leading/trailing hyphens
	name = strings.Trim(name, "-")
	
	// Ensure it doesn't start or end with slash
	name = strings.Trim(name, "/")
	
	return name
}

// extractCommitType extracts the type from conventional commit format
func extractCommitType(commitMessage string) string {
	// Match conventional commit format: type(scope): description
	reg := regexp.MustCompile(`^([a-zA-Z]+)(\([^)]*\))?:\s*`)
	matches := reg.FindStringSubmatch(commitMessage)
	if len(matches) > 1 {
		return strings.ToLower(matches[1])
	}
	return ""
}

// mapCommitTypeToBranchType maps conventional commit types to branch types
func mapCommitTypeToBranchType(commitType string) string {
	mapping := map[string]string{
		"feat":     "feature",
		"feature":  "feature",
		"fix":      "bugfix",
		"bugfix":   "bugfix",
		"hotfix":   "hotfix",
		"docs":     "docs",
		"doc":      "docs",
		"style":    "style",
		"refactor": "refactor",
		"test":     "test",
		"chore":    "chore",
		"ci":       "ci",
		"build":    "build",
	}
	
	if branchType, exists := mapping[commitType]; exists {
		return branchType
	}
	return "feature" // default
}

// extractKeywords extracts meaningful keywords from commit message
func extractKeywords(commitMessage string) []string {
	// Remove conventional commit prefix
	reg := regexp.MustCompile(`^[a-zA-Z]+(\([^)]*\))?:\s*`)
	message := reg.ReplaceAllString(commitMessage, "")
	
	// Split into words and filter
	words := strings.Fields(strings.ToLower(message))
	var keywords []string
	
	// Skip common words
	skipWords := map[string]bool{
		"add": true, "remove": true, "update": true, "fix": true, "implement": true,
		"create": true, "delete": true, "modify": true, "change": true, "improve": true,
		"the": true, "a": true, "an": true, "and": true, "or": true, "but": true,
		"in": true, "on": true, "at": true, "to": true, "for": true, "of": true,
		"with": true, "by": true, "from": true, "up": true, "out": true, "if": true,
		"then": true, "than": true, "when": true, "where": true, "why": true, "how": true,
	}
	
	for _, word := range words {
		// Clean word
		word = strings.Trim(word, ".,!?;:")
		if len(word) > 2 && !skipWords[word] {
			keywords = append(keywords, word)
		}
	}
	
	return keywords
}

// analyzeFileContext extracts context from changed file paths
func analyzeFileContext(changedFiles []string) string {
	if len(changedFiles) == 0 {
		return ""
	}
	
	// Look for common patterns in file paths
	patterns := map[string]string{
		"auth":     "authentication",
		"user":     "user-management",
		"api":      "api-changes",
		"ui":       "ui-updates",
		"test":     "testing",
		"doc":      "documentation",
		"config":   "configuration",
		"db":       "database",
		"model":    "data-models",
		"service":  "services",
		"util":     "utilities",
		"component": "components",
	}
	
	for _, file := range changedFiles {
		fileLower := strings.ToLower(file)
		for pattern, context := range patterns {
			if strings.Contains(fileLower, pattern) {
				return context
			}
		}
	}
	
	return ""
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
