package prompt

import (
	"fmt"
	"strings"
)

// Builder handles prompt engineering for AI commit message generation
type Builder struct{}

// New creates a new prompt builder
func New() *Builder {
	return &Builder{}
}

// CommitStyle represents different commit message styles
type CommitStyle string

const (
	ConventionalStyle CommitStyle = "conventional"
	SimpleStyle       CommitStyle = "simple"
	DetailedStyle     CommitStyle = "detailed"
	GitmojiStyle      CommitStyle = "gitmoji"
)

// BuildPrompt creates a well-structured prompt for AI commit message generation
func (b *Builder) BuildPrompt(diffLines []string) string {
	return b.BuildPromptWithOptions(diffLines, GitmojiStyle, "English")
}

// BuildPromptWithOptions creates a prompt with configurable style and language
func (b *Builder) BuildPromptWithOptions(diffLines []string, style CommitStyle, language string) string {
	return b.BuildPromptWithUserSignature(diffLines, style, language, "")
}

// BuildPromptWithUserSignature creates a prompt with user signature for Signed-off-by footer
func (b *Builder) BuildPromptWithUserSignature(diffLines []string, style CommitStyle, language string, userSignature string) string {
	return b.BuildPromptWithUserSignatureAndPrevious(diffLines, style, language, userSignature, "")
}

// BuildPromptWithUserSignatureAndPrevious creates a prompt with user signature and previous message for regeneration
func (b *Builder) BuildPromptWithUserSignatureAndPrevious(diffLines []string, style CommitStyle, language string, userSignature string, previousMessage string) string {
	var prompt strings.Builder

	// Generate style-specific instructions with user signature
	styleInstructions := b.getStyleInstructionsWithSignature(style, userSignature)

	if previousMessage != "" {
		prompt.WriteString(fmt.Sprintf(`You are an expert Git commit message generator. Generate a DIFFERENT %s commit message in %s for the following changes.

IMPORTANT: The user has requested a new commit message because they didn't like the previous one. Please generate a completely different message with different wording, focus, or structure while maintaining the same technical accuracy.

PREVIOUS MESSAGE TO AVOID:
%s

%s

ANALYSIS OF CHANGES:
`, style, language, previousMessage, styleInstructions))
	} else {
		prompt.WriteString(fmt.Sprintf(`You are an expert Git commit message generator. Generate a %s commit message in %s for the following changes.

CRITICAL INSTRUCTION: You must analyze the actual git diff provided below and create a commit message based on the REAL file changes, function modifications, and code additions/deletions shown. Do not use generic examples or templates.

%s

ANALYSIS OF CHANGES:
`, style, language, styleInstructions))
	}

	// Analyze the diff to provide context
	analysis := b.analyzeDiff(diffLines)
	prompt.WriteString(analysis)

	prompt.WriteString("\n\nGIT DIFF:\n")
	prompt.WriteString("```diff\n")

	// Include relevant parts of the diff (limit to avoid token overflow)
	diffContent := b.filterDiff(diffLines)
	prompt.WriteString(diffContent)

	prompt.WriteString("\n```\n\n")
	prompt.WriteString(`CRITICAL: Analyze the ACTUAL git diff above and generate a commit message based on the REAL changes shown, not generic examples.

IMPORTANT FORMATTING RULES:
- Subject line (first line): Keep under 72 characters
- Empty line after subject
- Body: Explain what and why, wrap at 72 characters per line
- Use markdown formatting in the body for better GitHub display
- Empty line before footer
- Footer: Include "Signed-off-by:" and any other trailers

MARKDOWN FORMATTING FOR GITHUB:
- Use **bold** for emphasis on important changes
- Use backticks for file names, functions, and technical terms
- Use bullet points with - for lists
- Use > for important notes or quotes
- Use ### for subsections if needed

STRUCTURE TEMPLATE (adapt to your actual changes):
🎉 type(scope): describe the actual change from the diff

Explain what was actually changed in the files shown above and why it was
necessary based on the real diff content.

**Changes made:**
- **Action** actual_file.ext to do something specific
- **Action** real_function() based on the diff
- **Action** configuration based on what was actually changed

> **Note:** Include relevant context from the actual changes.

**Technical details:**
- List actual files that were modified from the diff
- Mention real functions/variables that were changed
- Reference actual technical changes shown

Signed-off-by: Name <email>

IMPORTANT: Base your commit message ONLY on the git diff provided above. Do not use generic examples. Analyze the actual file changes, function modifications, and code additions/deletions shown in the diff.

Generate the commit message now:`)

	return prompt.String()
}

// BuildPromptWithContext creates a prompt with additional repository context
func (b *Builder) BuildPromptWithContext(diffLines []string, repoName, branch string, fileCount int) string {
	basePrompt := b.BuildPrompt(diffLines)

	contextInfo := fmt.Sprintf(`
REPOSITORY CONTEXT:
- Repository: %s
- Branch: %s
- Files changed: %d

`, repoName, branch, fileCount)

	// Insert context after the rules but before the diff analysis
	parts := strings.Split(basePrompt, "ANALYSIS OF CHANGES:")
	if len(parts) == 2 {
		return parts[0] + contextInfo + "ANALYSIS OF CHANGES:" + parts[1]
	}

	return contextInfo + basePrompt
}

// analyzeDiff analyzes the git diff to understand the nature of changes
func (b *Builder) analyzeDiff(diffLines []string) string {
	var analysis strings.Builder

	stats := b.calculateStats(diffLines)
	changedFiles := b.extractChangedFiles(diffLines)
	changeTypes := b.identifyChangeTypes(diffLines)

	analysis.WriteString(fmt.Sprintf("- Files changed: %d\n", len(changedFiles)))
	analysis.WriteString(fmt.Sprintf("- Lines added: %d, removed: %d\n", stats.Added, stats.Removed))

	if len(changedFiles) > 0 {
		analysis.WriteString("- Modified files: ")
		fileList := make([]string, 0, len(changedFiles))
		for file := range changedFiles {
			fileList = append(fileList, file)
		}
		analysis.WriteString(strings.Join(fileList, ", "))
		analysis.WriteString("\n")
	}

	if len(changeTypes) > 0 {
		analysis.WriteString("- Change types detected: ")
		analysis.WriteString(strings.Join(changeTypes, ", "))
		analysis.WriteString("\n")
	}

	return analysis.String()
}

// calculateStats calculates basic statistics from the diff
func (b *Builder) calculateStats(diffLines []string) DiffStats {
	stats := DiffStats{}

	for _, line := range diffLines {
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			stats.Added++
		} else if strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---") {
			stats.Removed++
		}
	}

	return stats
}

// extractChangedFiles extracts the list of changed files from the diff
func (b *Builder) extractChangedFiles(diffLines []string) map[string]bool {
	files := make(map[string]bool)

	for _, line := range diffLines {
		if strings.HasPrefix(line, "diff --git") {
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				// Extract filename from "diff --git a/file b/file"
				file := strings.TrimPrefix(parts[3], "b/")
				files[file] = true
			}
		}
	}

	return files
}

// identifyChangeTypes identifies the types of changes based on file patterns and content
func (b *Builder) identifyChangeTypes(diffLines []string) []string {
	var types []string
	typeMap := make(map[string]bool)

	// Check file patterns
	for _, line := range diffLines {
		if strings.HasPrefix(line, "diff --git") {
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				file := strings.TrimPrefix(parts[3], "b/")

				// Identify change type based on file extension/name
				switch {
				case strings.HasSuffix(file, ".md") || strings.HasSuffix(file, ".txt") || strings.HasSuffix(file, ".rst"):
					typeMap["documentation"] = true
				case strings.HasSuffix(file, "_test.go") || strings.HasSuffix(file, ".test.js") || strings.Contains(file, "test"):
					typeMap["testing"] = true
				case strings.Contains(file, "config") || strings.HasSuffix(file, ".json") || strings.HasSuffix(file, ".yaml") || strings.HasSuffix(file, ".yml"):
					typeMap["configuration"] = true
				case strings.HasSuffix(file, ".css") || strings.HasSuffix(file, ".scss") || strings.HasSuffix(file, ".less"):
					typeMap["styling"] = true
				case file == "go.mod" || file == "go.sum" || file == "package.json" || file == "requirements.txt":
					typeMap["dependencies"] = true
				case strings.Contains(file, "docker") || strings.Contains(file, "ci") || strings.Contains(file, ".github"):
					typeMap["build/ci"] = true
				default:
					typeMap["code"] = true
				}
			}
		}
	}

	// Check content patterns
	contentPatterns := map[string]string{
		"bug fix":     `(fix|bug|error|issue|problem)`,
		"feature":     `(add|new|feature|implement)`,
		"refactor":    `(refactor|restructure|reorganize)`,
		"performance": `(performance|optimize|speed|fast)`,
		"security":    `(security|auth|permission|vulnerability)`,
	}

	diffContent := strings.ToLower(strings.Join(diffLines, " "))
	for changeType, pattern := range contentPatterns {
		if strings.Contains(diffContent, pattern) {
			typeMap[changeType] = true
		}
	}

	// Convert map to slice
	for changeType := range typeMap {
		types = append(types, changeType)
	}

	return types
}

// filterDiff filters the diff to include only the most relevant parts
func (b *Builder) filterDiff(diffLines []string) string {
	const maxLines = 100 // Limit diff size to avoid token overflow

	if len(diffLines) <= maxLines {
		return strings.Join(diffLines, "\n")
	}

	// Include file headers and first few lines of each file change
	var filtered []string
	var currentFileLines int
	const maxLinesPerFile = 20

	for _, line := range diffLines {
		if strings.HasPrefix(line, "diff --git") ||
			strings.HasPrefix(line, "index ") ||
			strings.HasPrefix(line, "---") ||
			strings.HasPrefix(line, "+++") ||
			strings.HasPrefix(line, "@@") {
			filtered = append(filtered, line)
			currentFileLines = 0
		} else if currentFileLines < maxLinesPerFile {
			filtered = append(filtered, line)
			currentFileLines++
		} else if currentFileLines == maxLinesPerFile {
			filtered = append(filtered, "... (truncated)")
			currentFileLines++
		}

		if len(filtered) >= maxLines {
			filtered = append(filtered, "... (diff truncated)")
			break
		}
	}

	return strings.Join(filtered, "\n")
}

// getStyleInstructions returns style-specific instructions for commit message generation
func (b *Builder) getStyleInstructions(style CommitStyle) string {
	return b.getStyleInstructionsWithSignature(style, "")
}

// getStyleInstructionsWithSignature returns style-specific instructions with user signature
func (b *Builder) getStyleInstructionsWithSignature(style CommitStyle, userSignature string) string {
	// Use default signature if none provided
	signature := userSignature
	if signature == "" {
		signature = "gcommit <gcommit@ai.dev>"
	}
	switch style {
	case ConventionalStyle:
		return `RULES:
1. Follow conventional commit format: type(scope): description
2. Use these types: feat, fix, docs, style, refactor, test, chore, perf, ci, build
3. Keep the subject line under 50 characters
4. Use imperative mood (e.g., "add", "fix", "update", not "added", "fixed", "updated")
5. Don't end the subject line with a period
6. If the change affects multiple areas, choose the most significant one
7. Be specific but concise

EXAMPLES:
- feat(auth): add OAuth2 login support
- fix(api): resolve null pointer exception in user handler
- docs(readme): update installation instructions
- refactor(utils): simplify date formatting logic
- test(user): add unit tests for validation
- chore(deps): update dependencies to latest versions`

	case SimpleStyle:
		return `RULES:
1. Write a simple, clear commit message
2. Use imperative mood (e.g., "add", "fix", "update")
3. Keep it under 50 characters
4. Focus on what was changed
5. Don't use prefixes or special formatting

EXAMPLES:
- Add user authentication
- Fix database connection issue
- Update documentation
- Remove unused code
- Improve error handling`

	case DetailedStyle:
		return `RULES:
1. Write a detailed commit message with subject and body
2. Subject line: under 72 characters, imperative mood, conventional format
3. Body: explain what was changed and why, provide context and impact
4. Separate subject and body with blank line
5. Use conventional commit format: type(scope): description
6. Body should be descriptive and explain the reasoning behind changes
7. Include specific details about what was updated, added, or fixed
8. Mention the benefits or impact of the changes

EXAMPLES:
- fix: update dependencies and improve API response handling

  This commit updates several dependencies to their latest versions,
  including updates to core libraries. These updates bring in bug fixes,
  performance improvements, and new features from the respective libraries.
  
  Additionally, this commit improves error handling in the API response
  processing. It now returns proper errors when the response contains no
  candidates, preventing panics when accessing empty collections.

- feat(auth): implement OAuth2 authentication system

  Add comprehensive OAuth2 authentication flow supporting Google and GitHub
  providers. This includes token validation, user profile fetching, and
  session management. The implementation uses industry-standard security
  practices and provides fallback mechanisms for authentication failures.
  
  This improves user experience by eliminating the need to create and
  remember additional passwords while maintaining security standards.`

	case GitmojiStyle:
		return fmt.Sprintf(`RULES:
1. Start with an appropriate gitmoji emoji that represents the change type
2. Follow with conventional commit format: emoji type(scope): description
3. Subject line: under 72 characters, imperative mood
4. Body: explain what was changed and why, provide detailed context
5. Use markdown formatting in the body for better GitHub display
6. Include a "Changes made:" section with bullet points of specific changes
7. End with "Signed-off-by: %s" footer
8. Use descriptive language and provide clear reasoning
9. Always include both subject and body sections separated by a blank line

MARKDOWN FORMATTING FOR GITHUB:
- Use **bold** for emphasis on important changes
- Use backticks for file names, functions, and technical terms
- Use bullet points with - for lists
- Use > for important notes or quotes
- Use ### for subsections if needed

GITMOJI REFERENCE:`, signature) + `
🎉 :tada: Initial commit
✨ :sparkles: New feature
🐛 :bug: Bug fix
🔧 :wrench: Configuration changes
📝 :memo: Documentation
🎨 :art: Code structure/format
⚡ :zap: Performance improvements
🔒 :lock: Security fixes
🚀 :rocket: Deployment
♻️ :recycle: Refactoring
🧪 :test_tube: Tests
🔥 :fire: Remove code/files
📦 :package: Dependencies
🚚 :truck: Move/rename files

EXAMPLE STRUCTURE (adapt to your actual changes):
🔧 fix(module): describe the actual fix from the diff

Brief explanation of what was actually changed and why it was necessary
based on the real changes shown in the git diff above.

**Changes made:**
- **Action** actual_file.ext based on the diff content
- **Action** real_function() according to what was modified
- **Action** specific_configuration based on actual changes

> **Note:** Include relevant context from the actual changes shown.

**Technical details:**
- List actual files modified in the diff
- Mention real functions/variables changed
- Reference actual technical modifications

Signed-off-by: ` + signature + `

CRITICAL: Do not copy these examples. Analyze the actual git diff provided above and create a commit message based on the REAL changes shown in the diff content.`

	default:
		return b.getStyleInstructions(ConventionalStyle)
	}
}

// DiffStats contains statistics about the diff
type DiffStats struct {
	Added   int
	Removed int
}
