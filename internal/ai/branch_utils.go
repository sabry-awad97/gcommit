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
