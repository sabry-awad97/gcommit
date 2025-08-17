package ui

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"gcommit/internal/ai"
	"gcommit/internal/git"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
)

// Client handles beautiful terminal UI operations
type Client struct {
	verbose bool
	spinner *Spinner
}

// New creates a new UI client
func New(verbose bool) *Client {
	return &Client{
		verbose: verbose,
		spinner: NewSpinner(),
	}
}

// getTerminalWidth returns the terminal width, with a fallback to 80
func getTerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 80 // Fallback width
	}
	if width < 40 {
		return 40 // Minimum width
	}
	return width
}

// CopyToClipboard copies text to the system clipboard with proper error handling
func (c *Client) CopyToClipboard(text string) error {
	err := clipboard.WriteAll(text)
	if err != nil {
		return fmt.Errorf("failed to copy to clipboard: %w", err)
	}
	return nil
}

// ShowClipboardSuccess displays a success message for clipboard operations
func (c *Client) ShowClipboardSuccess() {
	c.ShowSuccess("📋 Commit message copied to clipboard!")
}

// Color scheme
var (
	primaryColor = lipgloss.Color("#00D9FF")
	successColor = lipgloss.Color("#00FF87")
	warningColor = lipgloss.Color("#FFD700")
	errorColor   = lipgloss.Color("#FF6B6B")
	mutedColor   = lipgloss.Color("#6C7B7F")
)

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			Padding(0, 1)

	successStyle = lipgloss.NewStyle().
			Foreground(successColor).
			Bold(true)

	warningStyle = lipgloss.NewStyle().
			Foreground(warningColor).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	infoStyle = lipgloss.NewStyle().
			Foreground(mutedColor)

	// Note: These styles will be dynamically sized in the functions that use them
)

// ShowTitle displays the application title
func (c *Client) ShowTitle() {
	title := titleStyle.Render("🤖 gcommit - AI-powered Git commit assistant")
	fmt.Println(title)
}

// ShowSuccess displays a success message
func (c *Client) ShowSuccess(message string) {
	fmt.Println(successStyle.Render("✅ " + message))
}

// ShowWarning displays a warning message
func (c *Client) ShowWarning(message string) {
	fmt.Println(warningStyle.Render("⚠️  " + message))
}

// ShowError displays an error message
func (c *Client) ShowError(message string) {
	fmt.Println(errorStyle.Render("❌ " + message))
}

// ShowInfo displays an info message
func (c *Client) ShowInfo(message string) {
	fmt.Println(infoStyle.Render(message))
}

// ShowVerboseInfo displays an info message only in verbose mode
func (c *Client) ShowVerboseInfo(message string) {
	if c.verbose {
		fmt.Println(infoStyle.Render("ℹ️  " + message))
	}
}

// ShowCommitMessage displays the generated commit message in a beautiful box with markdown parsing
func (c *Client) ShowCommitMessage(message string) {
	// Get terminal width and calculate optimal dimensions
	termWidth := getTerminalWidth()

	// Calculate content width accounting for borders, padding, and margins
	// Border: 2 chars, Padding: 4 chars (2 left + 2 right), Margin: 2 chars
	borderAndPadding := 8
	contentWidth := max(termWidth-borderAndPadding, 40) // Minimum 40 chars

	// Create dynamic commit message style with full terminal utilization
	commitMessageStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(1, 2).
		Margin(1, 0).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primaryColor).
		Width(termWidth - 2) // Full terminal width minus border chars

	// Apply intelligent text wrapping with markdown preservation
	wrappedMessage := c.wrapTextWithMarkdown(message, contentWidth)

	// Parse markdown after wrapping to preserve styling
	parsedMessage := c.parseMarkdown(wrappedMessage)

	formatted := commitMessageStyle.Render(parsedMessage)
	fmt.Println(formatted)
}

// parseMarkdown parses markdown formatting and applies colors
func (c *Client) parseMarkdown(text string) string {
	// Define styles for different markdown elements
	boldStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD700")).Bold(true)
	codeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#00D9FF"))
	quoteStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF87")).Italic(true)
	headerStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF79C6")).Bold(true)

	// Parse **bold** text
	boldRegex := regexp.MustCompile(`\*\*(.*?)\*\*`)
	text = boldRegex.ReplaceAllStringFunc(text, func(match string) string {
		content := strings.Trim(match, "*")
		return boldStyle.Render(content)
	})

	// Parse `code` text
	codeRegex := regexp.MustCompile("`([^`]+)`")
	text = codeRegex.ReplaceAllStringFunc(text, func(match string) string {
		content := strings.Trim(match, "`")
		return codeStyle.Render(content)
	})

	// Parse > quotes
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if after, ok :=strings.CutPrefix(strings.TrimSpace(line), ">"); ok  {
			quotedText := strings.TrimSpace(after)
			lines[i] = "▌ " + quoteStyle.Render(quotedText)
		}
	}
	text = strings.Join(lines, "\n")

	// Parse ### headers
	headerRegex := regexp.MustCompile(`^###\s+(.+)$`)
	lines = strings.Split(text, "\n")
	for i, line := range lines {
		if headerRegex.MatchString(line) {
			matches := headerRegex.FindStringSubmatch(line)
			if len(matches) > 1 {
				lines[i] = headerStyle.Render("● " + matches[1])
			}
		}
	}
	text = strings.Join(lines, "\n")

	return text
}

// wrapTextWithMarkdown wraps text while preserving markdown formatting and structure
func (c *Client) wrapTextWithMarkdown(text string, width int) string {
	// Split by existing newlines first to preserve structure
	paragraphs := strings.Split(text, "\n")
	var wrappedParagraphs []string

	for _, paragraph := range paragraphs {
		// Preserve leading/trailing whitespace for formatting
		originalParagraph := paragraph
		trimmedParagraph := strings.TrimSpace(paragraph)

		// Empty lines should be preserved exactly
		if trimmedParagraph == "" {
			wrappedParagraphs = append(wrappedParagraphs, originalParagraph)
			continue
		}

		// Preserve special formatting lines (headers, bullets, quotes)
		if c.isSpecialFormattingLine(trimmedParagraph) {
			// For special lines, only wrap if they're extremely long
			if runewidth.StringWidth(trimmedParagraph) <= width {
				wrappedParagraphs = append(wrappedParagraphs, originalParagraph)
				continue
			}
			// For very long special lines, wrap but preserve prefix
			wrapped := c.wrapSpecialLine(originalParagraph, width)
			wrappedParagraphs = append(wrappedParagraphs, wrapped)
			continue
		}

		// If paragraph fits within width, keep as is
		if runewidth.StringWidth(trimmedParagraph) <= width {
			wrappedParagraphs = append(wrappedParagraphs, originalParagraph)
			continue
		}

		// Wrap long paragraphs with markdown awareness
		wrapped := c.wrapParagraphWithMarkdown(originalParagraph, width)
		wrappedParagraphs = append(wrappedParagraphs, wrapped)
	}

	return strings.Join(wrappedParagraphs, "\n")
}

// isSpecialFormattingLine checks if a line has special markdown formatting
func (c *Client) isSpecialFormattingLine(line string) bool {
	trimmed := strings.TrimSpace(line)

	// Headers
	if strings.HasPrefix(trimmed, "#") {
		return true
	}

	// Bullet points
	if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "• ") {
		return true
	}

	// Quotes
	if strings.HasPrefix(trimmed, "> ") {
		return true
	}

	// Numbered lists
	if len(trimmed) > 2 && trimmed[1] == '.' && trimmed[0] >= '0' && trimmed[0] <= '9' {
		return true
	}

	return false
}

// wrapSpecialLine wraps special formatting lines while preserving their prefix
func (c *Client) wrapSpecialLine(line string, width int) string {
	trimmed := strings.TrimSpace(line)

	// Extract prefix and content
	var prefix, content string

	if strings.HasPrefix(trimmed, "### ") {
		prefix = "### "
		content = strings.TrimPrefix(trimmed, "### ")
	} else if strings.HasPrefix(trimmed, "## ") {
		prefix = "## "
		content = strings.TrimPrefix(trimmed, "## ")
	} else if strings.HasPrefix(trimmed, "# ") {
		prefix = "# "
		content = strings.TrimPrefix(trimmed, "# ")
	} else if strings.HasPrefix(trimmed, "- ") {
		prefix = "- "
		content = strings.TrimPrefix(trimmed, "- ")
	} else if strings.HasPrefix(trimmed, "* ") {
		prefix = "* "
		content = strings.TrimPrefix(trimmed, "* ")
	} else if strings.HasPrefix(trimmed, "• ") {
		prefix = "• "
		content = strings.TrimPrefix(trimmed, "• ")
	} else if strings.HasPrefix(trimmed, "> ") {
		prefix = "> "
		content = strings.TrimPrefix(trimmed, "> ")
	} else {
		// Fallback for other special lines
		return line
	}

	// Calculate available width for content
	prefixWidth := runewidth.StringWidth(prefix)
	contentWidth := width - prefixWidth

	if contentWidth < 10 {
		// If not enough space, return as is
		return line
	}

	// Wrap the content part
	wrappedContent := c.wrapParagraphWithMarkdown(content, contentWidth)

	// Add prefix to each line
	lines := strings.Split(wrappedContent, "\n")
	for i, contentLine := range lines {
		if i == 0 {
			lines[i] = prefix + contentLine
		} else {
			// Indent continuation lines
			lines[i] = strings.Repeat(" ", prefixWidth) + contentLine
		}
	}

	return strings.Join(lines, "\n")
}

// wrapParagraphWithMarkdown wraps a paragraph while preserving inline markdown
func (c *Client) wrapParagraphWithMarkdown(paragraph string, width int) string {
	// Split into words while preserving markdown tokens
	words := c.splitWordsWithMarkdown(paragraph)
	if len(words) == 0 {
		return paragraph
	}

	var lines []string
	var currentLine strings.Builder

	for _, word := range words {
		// Calculate visual width (important for styled text)
		currentLineWidth := runewidth.StringWidth(currentLine.String())
		wordWidth := runewidth.StringWidth(word)

		// If adding this word would exceed width, start new line
		if currentLine.Len() > 0 && currentLineWidth+1+wordWidth > width {
			lines = append(lines, currentLine.String())
			currentLine.Reset()
		}

		if currentLine.Len() > 0 {
			currentLine.WriteString(" ")
		}
		currentLine.WriteString(word)
	}

	// Add the last line if it has content
	if currentLine.Len() > 0 {
		lines = append(lines, currentLine.String())
	}

	return strings.Join(lines, "\n")
}

// splitWordsWithMarkdown splits text into words while keeping markdown tokens intact
func (c *Client) splitWordsWithMarkdown(text string) []string {
	// This function ensures that markdown tokens like **bold** or `code`
	// are not split across lines

	var words []string
	var currentWord strings.Builder
	inMarkdown := false
	markdownChar := byte(0)

	for i := 0; i < len(text); i++ {
		char := text[i]

		// Handle markdown delimiters
		if !inMarkdown && (char == '*' || char == '`') {
			// Check for double asterisk
			if char == '*' && i+1 < len(text) && text[i+1] == '*' {
				inMarkdown = true
				markdownChar = '*'
				currentWord.WriteByte(char)
				i++ // Skip next asterisk
				currentWord.WriteByte(text[i])
				continue
			} else if char == '`' {
				inMarkdown = true
				markdownChar = '`'
				currentWord.WriteByte(char)
				continue
			}
		} else if inMarkdown {
			currentWord.WriteByte(char)
			// Check for end of markdown
			if markdownChar == '*' && char == '*' && i+1 < len(text) && text[i+1] == '*' {
				i++ // Skip next asterisk
				currentWord.WriteByte(text[i])
				inMarkdown = false
				markdownChar = 0
				continue
			} else if markdownChar == '`' && char == '`' {
				inMarkdown = false
				markdownChar = 0
				continue
			}
			continue
		}

		// Handle regular characters
		if char == ' ' || char == '\t' {
			if currentWord.Len() > 0 {
				words = append(words, currentWord.String())
				currentWord.Reset()
			}
		} else {
			currentWord.WriteByte(char)
		}
	}

	// Add the last word if it has content
	if currentWord.Len() > 0 {
		words = append(words, currentWord.String())
	}

	return words
}

// ShowSpinner displays a spinner with a message
func (c *Client) ShowSpinner(message string) {
	c.spinner.Start(message)
}

// HideSpinner hides the spinner
func (c *Client) HideSpinner() {
	c.spinner.Stop()
}

// ShowCommitMessageForReview displays the commit message in a scrollable format for review
func (c *Client) ShowCommitMessageForReview(message string) {
	lines := strings.Split(message, "\n")

	// If message is short, just display it normally
	if len(lines) <= 15 {
		messageStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(1).
			Width(getTerminalWidth() - 4)

		fmt.Print("\n")
		fmt.Println(messageStyle.Render(message))
		fmt.Print("\n")
		return
	}

	// For long messages, show a scrollable preview with instructions
	previewLines := 12
	preview := strings.Join(lines[:previewLines], "\n")

	messageStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primaryColor).
		Padding(1).
		Width(getTerminalWidth() - 4)

	helpStyle := lipgloss.NewStyle().
		Foreground(mutedColor).
		Italic(true).
		Border(lipgloss.NormalBorder(), true, false, false, false).
		BorderForeground(mutedColor).
		Padding(0, 1)

	fmt.Print("\n")
	fmt.Println(messageStyle.Render(preview))
	fmt.Println(helpStyle.Render(fmt.Sprintf("📄 Showing first %d lines of %d total lines. Use 'Edit message' to view/modify the full content.", previewLines, len(lines))))
	fmt.Print("\n")
}

// ShowScrollableMessage displays a message in a scrollable viewport
func (c *Client) ShowScrollableMessage(message string) error {
	// Use the streaming UI to show the message in a scrollable format
	model := NewScrollableMessageModel(message, getTerminalWidth())

	program := tea.NewProgram(&model)

	_, err := program.Run()
	if err != nil {
		return fmt.Errorf("failed to run scrollable message viewer: %w", err)
	}

	return nil
}

// ReviewCommitMessage allows the user to review and potentially edit the commit message
func (c *Client) ReviewCommitMessage(message string) (string, string, bool, error) {
	return c.ReviewCommitMessageWithOptions(message, false)
}

// ReviewCommitMessageWithOptions allows the user to review and potentially edit the commit message
func (c *Client) ReviewCommitMessageWithOptions(message string, skipPreview bool) (string, string, bool, error) {
	c.HideSpinner()

	// Show the commit message preview only if not skipping (e.g., when streaming wasn't used)
	if !skipPreview {
		c.ShowCommitMessageForReview(message)
	}

	var action string
	var editedMessage string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("What would you like to do with this commit message?").
				Description("💡 Choose 'View full message' to scroll through long content").
				Options(
					huh.NewOption("✅ Use as-is", "use"),
					huh.NewOption("👁️  View full message", "view"),
					huh.NewOption("✏️  Edit message", "edit"),
					huh.NewOption("📋 Copy to clipboard", "copy"),
					huh.NewOption("🔄 Regenerate", "regenerate"),
					huh.NewOption("❌ Cancel", "cancel"),
				).
				Value(&action),
		),
	)

	if err := form.Run(); err != nil {
		return "", "", false, fmt.Errorf("failed to show review form: %w", err)
	}

	switch action {
	case "use":
		return message, "", true, nil
	case "view":
		// Show the full message in a scrollable viewer
		if err := c.ShowScrollableMessage(message); err != nil {
			c.ShowError(fmt.Sprintf("Failed to show message viewer: %v", err))
		}
		// After viewing, return to the review menu (skip preview since we just viewed it)
		return c.ReviewCommitMessageWithOptions(message, true)
	case "edit":
		// For long messages, use a textarea instead of single-line text input
		editForm := huh.NewForm(
			huh.NewGroup(
				huh.NewText().
					Title("Edit your commit message:").
					Description("💡 Tip: Use Ctrl+C to cancel, Enter to confirm").
					Value(&editedMessage).
					Placeholder(message).
					CharLimit(2000), // Allow longer commit messages
			),
		)

		if err := editForm.Run(); err != nil {
			// Check if user cancelled the operation
			if err.Error() == "user aborted" || err.Error() == "interrupt" {
				return "", "", false, fmt.Errorf("operation cancelled by user")
			}
			return "", "", false, fmt.Errorf("failed to show edit form: %w", err)
		}

		if strings.TrimSpace(editedMessage) == "" {
			editedMessage = message
		}

		return editedMessage, "", true, nil
	case "copy":
		// Copy to clipboard and show success message
		if err := c.CopyToClipboard(message); err != nil {
			c.ShowError(fmt.Sprintf("Failed to copy to clipboard: %v", err))
			// Continue with the review flow after error
			return c.ReviewCommitMessageWithOptions(message, true)
		}

		c.ShowClipboardSuccess()

		// After copying, continue with the review flow
		return c.ReviewCommitMessageWithOptions(message, true)
	case "regenerate":
		return "", "regenerate", false, nil
	case "cancel":
		return "", "", false, nil
	default:
		return "", "", false, nil
	}
}

// ShowDiffSummary displays a summary of the changes
func (c *Client) ShowDiffSummary(filesChanged int, linesAdded, linesRemoved int) {
	summary := fmt.Sprintf("📊 Changes: %d files, +%d/-%d lines", filesChanged, linesAdded, linesRemoved)

	// Create dynamic box style with full terminal width
	termWidth := getTerminalWidth()
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primaryColor).
		Padding(1, 2).
		Margin(1, 0).
		Width(termWidth - 2) // Full width minus border

	content := boxStyle.Render(summary)
	fmt.Println(content)
}

// ConfirmAction asks for user confirmation
func (c *Client) ConfirmAction(message string) (bool, error) {
	var confirm bool

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(message).
				Value(&confirm),
		),
	)

	if err := form.Run(); err != nil {
		// Check if user cancelled the operation
		if err.Error() == "user aborted" || err.Error() == "interrupt" {
			return false, fmt.Errorf("operation cancelled by user")
		}
		return false, fmt.Errorf("failed to show confirmation: %w", err)
	}

	return confirm, nil
}

// Spinner represents a loading spinner
type Spinner struct {
	message string
	active  bool
	done    chan bool
	mu      sync.Mutex
}

// NewSpinner creates a new spinner
func NewSpinner() *Spinner {
	return &Spinner{
		done: make(chan bool),
	}
}

// Start starts the spinner with a message
func (s *Spinner) Start(message string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.active {
		return
	}

	s.message = message
	s.active = true

	go s.spin()
}

// Stop stops the spinner
func (s *Spinner) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.active {
		return
	}

	s.active = false

	// Send done signal in a non-blocking way
	select {
	case s.done <- true:
	default:
		// Channel might be full or closed, ignore
	}

	// Clear the spinner line
	fmt.Print("\r" + strings.Repeat(" ", len(s.message)+10) + "\r")
}

// spin runs the spinner animation
func (s *Spinner) spin() {
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	i := 0

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			s.mu.Lock()
			active := s.active
			message := s.message
			s.mu.Unlock()

			if active {
				frame := frames[i%len(frames)]
				fmt.Printf("\r%s %s %s",
					lipgloss.NewStyle().Foreground(primaryColor).Render(frame),
					message,
					lipgloss.NewStyle().Foreground(mutedColor).Render("..."))
				i++
			}
		}
	}
}

// ShowFileSelection allows user to select files to stage with colorized status display
func (c *Client) ShowFileSelection(fileStatuses []git.FileStatus) ([]string, bool, error) {
	if len(fileStatuses) == 0 {
		return nil, false, fmt.Errorf("no files to select")
	}

	var action string
	var selectedFiles []string

	// First, ask what they want to do
	actionForm := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("📁 Unstaged changes found. What would you like to do?").
				Options(
					huh.NewOption("✅ Stage all files", "all"),
					huh.NewOption("📝 Select specific files", "select"),
					huh.NewOption("❌ Cancel", "cancel"),
				).
				Value(&action),
		),
	)

	if err := actionForm.Run(); err != nil {
		// Check if user cancelled the operation
		if err.Error() == "user aborted" || err.Error() == "interrupt" {
			return nil, false, fmt.Errorf("operation cancelled by user")
		}
		return nil, false, fmt.Errorf("failed to show action form: %w", err)
	}

	// Extract file paths for return
	filePaths := make([]string, len(fileStatuses))
	for i, fs := range fileStatuses {
		filePaths[i] = fs.Path
	}

	switch action {
	case "all":
		return filePaths, true, nil
	case "select":
		// Show file selection form with colorized status
		options := make([]huh.Option[string], len(fileStatuses))
		for i, fs := range fileStatuses {
			statusText, colorName := fs.GetStatusDisplay()
			var color lipgloss.Color
			switch colorName {
			case "green":
				color = lipgloss.Color("#00FF87")
			case "yellow":
				color = lipgloss.Color("#FFD700")
			case "red":
				color = lipgloss.Color("#FF6B6B")
			case "blue":
				color = lipgloss.Color("#74C0FC")
			case "magenta":
				color = lipgloss.Color("#FF79C6")
			case "cyan":
				color = lipgloss.Color("#8BE9FD")
			default:
				color = lipgloss.Color("#F8F8F2")
			}

			displayText := fmt.Sprintf("%s %s",
				lipgloss.NewStyle().Foreground(color).Bold(true).Render(statusText),
				fs.Path)
			options[i] = huh.NewOption(displayText, fs.Path)
		}

		selectForm := huh.NewForm(
			huh.NewGroup(
				huh.NewMultiSelect[string]().
					Title("Select files to stage:").
					Options(options...).
					Value(&selectedFiles),
			),
		)

		if err := selectForm.Run(); err != nil {
			// Check if user cancelled the operation
			if err.Error() == "user aborted" || err.Error() == "interrupt" {
				return nil, false, fmt.Errorf("operation cancelled by user")
			}
			return nil, false, fmt.Errorf("failed to show file selection: %w", err)
		}

		return selectedFiles, len(selectedFiles) > 0, nil
	case "cancel":
		return nil, false, nil
	default:
		return nil, false, nil
	}
}

// ShowStagingSummary displays a summary of staged files
func (c *Client) ShowStagingSummary(stagedFiles []string, allFiles bool) {
	var message string
	if allFiles {
		message = fmt.Sprintf("✅ Staged all files (%d files)", len(stagedFiles))
	} else {
		message = fmt.Sprintf("✅ Staged %d selected files", len(stagedFiles))
	}

	// Create dynamic box style with full terminal width
	termWidth := getTerminalWidth()
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primaryColor).
		Padding(1, 2).
		Margin(1, 0).
		Width(termWidth - 2) // Full width minus border

	content := boxStyle.Render(message)
	fmt.Println(content)

	if c.verbose && len(stagedFiles) <= 10 {
		c.ShowVerboseInfo("Staged files:")
		for _, file := range stagedFiles {
			fmt.Printf("  • %s\n", file)
		}
	}
}

// ProviderInfo holds information about an AI provider
type ProviderInfo struct {
	Name        string
	Description string
	Available   bool
	Error       string
}

// ShowProviderSelection allows user to select an AI provider
func (c *Client) ShowProviderSelection(providers []ProviderInfo) (string, error) {
	if len(providers) == 0 {
		return "", fmt.Errorf("no providers available")
	}

	var selectedProvider string

	// Create options for available providers only
	var options []huh.Option[string]
	for _, provider := range providers {
		if provider.Available {
			options = append(options, huh.NewOption(provider.Description, provider.Name))
		}
	}

	if len(options) == 0 {
		// Show error information for unavailable providers
		var errorMsg strings.Builder
		errorMsg.WriteString("No AI providers are currently available:\n\n")
		for _, provider := range providers {
			if !provider.Available {
				errorMsg.WriteString(fmt.Sprintf("❌ %s: %s\n", provider.Description, provider.Error))
			}
		}
		return "", fmt.Errorf("%s", errorMsg.String())
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("🤖 Choose your AI provider for commit message generation:").
				Description("Select the AI service you'd like to use").
				Options(options...).
				Value(&selectedProvider),
		),
	)

	if err := form.Run(); err != nil {
		// Check if user cancelled the operation
		if err.Error() == "user aborted" || err.Error() == "interrupt" {
			return "", fmt.Errorf("operation cancelled by user")
		}
		return "", fmt.Errorf("failed to show provider selection: %w", err)
	}

	return selectedProvider, nil
}

// ShowModelSelection allows user to select an Ollama model
func (c *Client) ShowModelSelection(models []string) (string, error) {
	if len(models) == 0 {
		return "", fmt.Errorf("no models available")
	}

	var selectedModel string

	// Create options for the select form
	options := make([]huh.Option[string], len(models))
	for i, model := range models {
		options[i] = huh.NewOption(model, model)
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("🏠 Select Ollama model for commit message generation:").
				Description("Choose from your locally available models").
				Options(options...).
				Value(&selectedModel),
		),
	)

	if err := form.Run(); err != nil {
		// Check if user cancelled the operation
		if err.Error() == "user aborted" || err.Error() == "interrupt" {
			return "", fmt.Errorf("operation cancelled by user")
		}
		return "", fmt.Errorf("failed to show model selection: %w", err)
	}

	return selectedModel, nil
}

// ShowMainBranchWarning shows a warning when committing to main branch
func (c *Client) ShowMainBranchWarning(branchName string) (string, error) {
	var action string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(fmt.Sprintf("⚠️  You're about to commit directly to '%s' branch", branchName)).
				Description("It's recommended to create a feature branch for your changes").
				Options(
					huh.NewOption("🌿 Create new branch and commit", "create_branch"),
					huh.NewOption("✅ Continue on "+branchName, "continue"),
					huh.NewOption("❌ Cancel", "cancel"),
				).
				Value(&action),
		),
	)

	if err := form.Run(); err != nil {
		// Check if user cancelled the operation
		if err.Error() == "user aborted" || err.Error() == "interrupt" {
			return "", fmt.Errorf("operation cancelled by user")
		}
		return "", fmt.Errorf("failed to show main branch warning: %w", err)
	}

	return action, nil
}

// ShowBranchSuggestions displays AI-generated branch name suggestions
func (c *Client) ShowBranchSuggestions(suggestions []ai.BranchSuggestion) (string, bool, error) {
	return c.showBranchSuggestionsInternal(suggestions)
}

// showBranchSuggestionsInternal is the internal implementation that can be called recursively
func (c *Client) showBranchSuggestionsInternal(suggestions []ai.BranchSuggestion) (string, bool, error) {
	if len(suggestions) == 0 {
		return "", false, fmt.Errorf("no branch suggestions available")
	}

	var selectedBranch string

	// Create options from suggestions
	options := make([]huh.Option[string], 0, len(suggestions)+1)
	for _, suggestion := range suggestions {
		label := fmt.Sprintf("%s (%s) - %s", suggestion.Name, suggestion.Type, suggestion.Description)
		options = append(options, huh.NewOption(label, suggestion.Name))
	}

	// Add custom and cancel options
	options = append(options, huh.NewOption("✏️  Enter custom branch name", "custom"))
	options = append(options, huh.NewOption("❌ Cancel branch creation", "cancel"))

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("🌿 Choose a branch name for your changes:").
				Description("AI-generated suggestions based on your commit").
				Options(options...).
				Value(&selectedBranch),
		),
	)

	if err := form.Run(); err != nil {
		// Check if user cancelled the operation
		if err.Error() == "user aborted" || err.Error() == "interrupt" {
			return "", false, fmt.Errorf("operation cancelled by user")
		}
		return "", false, fmt.Errorf("failed to show branch suggestions: %w", err)
	}

	switch selectedBranch {
	case "custom":
		// Show custom branch name input with option to cancel
		var customAction string
		var customBranch string

		// First, ask if they want to enter custom name or go back
		actionForm := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("Custom branch name").
					Options(
						huh.NewOption("✏️  Enter custom branch name", "enter"),
						huh.NewOption("🔙 Back to suggestions", "back"),
						huh.NewOption("❌ Cancel branch creation", "cancel"),
					).
					Value(&customAction),
			),
		)

		if err := actionForm.Run(); err != nil {
			// Check if user cancelled the operation
			if err.Error() == "user aborted" || err.Error() == "interrupt" {
				return "", false, fmt.Errorf("operation cancelled by user")
			}
			return "", false, fmt.Errorf("failed to show custom action form: %w", err)
		}

		switch customAction {
		case "enter":
			// Show input form
			inputForm := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().
						Title("Enter custom branch name:").
						Description("Use kebab-case format (e.g., feature/my-feature)").
						Value(&customBranch).
						Placeholder("feature/my-awesome-feature"),
				),
			)

			if err := inputForm.Run(); err != nil {
				// Check if user cancelled the operation
				if err.Error() == "user aborted" || err.Error() == "interrupt" {
					return "", false, fmt.Errorf("operation cancelled by user")
				}
				return "", false, fmt.Errorf("failed to show custom branch input: %w", err)
			}

			if strings.TrimSpace(customBranch) == "" {
				return "", false, fmt.Errorf("branch name cannot be empty")
			}

			return strings.TrimSpace(customBranch), true, nil

		case "back":
			// Recursively call the function to show suggestions again
			return c.showBranchSuggestionsInternal(suggestions)

		case "cancel":
			return "", false, fmt.Errorf("branch creation cancelled")

		default:
			return "", false, fmt.Errorf("invalid action selected")
		}

	case "cancel":
		return "", false, fmt.Errorf("branch creation cancelled")

	default:
		return selectedBranch, false, nil
	}
}

// ShowBranchCreationSuccess displays success message for branch creation
func (c *Client) ShowBranchCreationSuccess(branchName string) {
	c.ShowSuccess(fmt.Sprintf("🌿 Created and switched to branch: %s", branchName))
}

// ShowMergePrompt displays merge readiness prompt
func (c *Client) ShowMergePrompt(mergeInfo *git.MergeInfo) (string, error) {
	var action string

	// Create description with merge stats
	description := fmt.Sprintf("Branch '%s' is %d commits ahead",
		mergeInfo.SourceBranch, mergeInfo.CommitsAhead)

	if mergeInfo.CommitsBehind > 0 {
		description += fmt.Sprintf(" and %d commits behind '%s'",
			mergeInfo.CommitsBehind, mergeInfo.TargetBranch)
	}

	if len(mergeInfo.FilesChanged) > 0 {
		description += fmt.Sprintf(" • %d files changed", len(mergeInfo.FilesChanged))
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(fmt.Sprintf("🔀 Ready to merge '%s' into '%s'?",
					mergeInfo.SourceBranch, mergeInfo.TargetBranch)).
				Description(description).
				Options(
					huh.NewOption("🚀 Merge and delete feature branch", "merge_delete"),
					huh.NewOption("🔄 Merge but keep feature branch", "merge_keep"),
					huh.NewOption("📋 Copy merge command to clipboard", "copy_command"),
					huh.NewOption("👀 Preview merge (show diff summary)", "preview"),
					huh.NewOption("❌ Cancel merge", "cancel"),
				).
				Value(&action),
		),
	)

	if err := form.Run(); err != nil {
		// Check if user cancelled the operation
		if err.Error() == "user aborted" || err.Error() == "interrupt" {
			return "", fmt.Errorf("operation cancelled by user")
		}
		return "", fmt.Errorf("failed to show merge prompt: %w", err)
	}

	return action, nil
}

// ShowMergeStrategySelection displays merge strategy options
func (c *Client) ShowMergeStrategySelection(options []git.MergeOption) (git.MergeStrategy, error) {
	var selectedStrategy string

	// Create options from available strategies
	huhOptions := make([]huh.Option[string], 0)
	for _, option := range options {
		if option.Available {
			label := option.Name
			if option.Recommended {
				label += " ⭐ (Recommended)"
			}
			label += " - " + option.Description
			huhOptions = append(huhOptions, huh.NewOption(label, string(option.Strategy)))
		}
	}

	// Add cancel option
	huhOptions = append(huhOptions, huh.NewOption("❌ Cancel merge", "cancel"))

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("🔀 Choose merge strategy:").
				Description("Select how you want to merge the branches").
				Options(huhOptions...).
				Value(&selectedStrategy),
		),
	)

	if err := form.Run(); err != nil {
		// Check if user cancelled the operation
		if err.Error() == "user aborted" || err.Error() == "interrupt" {
			return "", fmt.Errorf("operation cancelled by user")
		}
		return "", fmt.Errorf("failed to show merge strategy selection: %w", err)
	}

	if selectedStrategy == "cancel" {
		return "", fmt.Errorf("merge cancelled")
	}

	return git.MergeStrategy(selectedStrategy), nil
}

// ShowMergePreview displays a preview of the merge
func (c *Client) ShowMergePreview(mergeInfo *git.MergeInfo) {
	// Create dynamic box style with full terminal width
	termWidth := getTerminalWidth()
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primaryColor).
		Padding(1, 2).
		Margin(1, 0).
		Width(termWidth - 2)

	preview := fmt.Sprintf(`📊 Merge Preview: %s → %s

📈 Commit Summary:
  • %d commits ahead of %s
  • %d commits behind %s

📁 Files Changed (%d):`,
		mergeInfo.SourceBranch, mergeInfo.TargetBranch,
		mergeInfo.CommitsAhead, mergeInfo.TargetBranch,
		mergeInfo.CommitsBehind, mergeInfo.TargetBranch,
		len(mergeInfo.FilesChanged))

	// Add file list (limit to first 10)
	fileCount := len(mergeInfo.FilesChanged)
	displayCount := min(fileCount, 10)

	for i := 0; i < displayCount; i++ {
		preview += fmt.Sprintf("\n  • %s", mergeInfo.FilesChanged[i])
	}

	if fileCount > 10 {
		preview += fmt.Sprintf("\n  ... and %d more files", fileCount-10)
	}

	// Add conflict warning if applicable
	if mergeInfo.HasConflicts {
		preview += "\n\n⚠️  Potential Conflicts Detected:"
		for _, file := range mergeInfo.ConflictFiles {
			preview += fmt.Sprintf("\n  ⚠️  %s", file)
		}
	}

	// Add merge strategy recommendation
	if mergeInfo.CanFastForward {
		preview += "\n\n✅ Fast-forward merge available (recommended)"
	} else {
		preview += "\n\n🔀 Merge commit will be created"
	}

	content := boxStyle.Render(preview)
	fmt.Println(content)
}

// ShowMergeConflicts displays merge conflict information
func (c *Client) ShowMergeConflicts(conflictFiles []string) (string, error) {
	var action string

	description := fmt.Sprintf("⚠️  %d files have merge conflicts that need to be resolved", len(conflictFiles))

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("🚨 Merge Conflicts Detected").
				Description(description).
				Options(
					huh.NewOption("🛠️  Open conflict resolution guide", "guide"),
					huh.NewOption("📝 Show conflicted files", "show_files"),
					huh.NewOption("🔄 Retry merge after manual resolution", "retry"),
					huh.NewOption("❌ Abort merge", "abort"),
				).
				Value(&action),
		),
	)

	if err := form.Run(); err != nil {
		// Check if user cancelled the operation
		if err.Error() == "user aborted" || err.Error() == "interrupt" {
			return "", fmt.Errorf("operation cancelled by user")
		}
		return "", fmt.Errorf("failed to show merge conflicts: %w", err)
	}

	return action, nil
}

// ShowPostMergeActions displays post-merge action options
func (c *Client) ShowPostMergeActions(sourceBranch, targetBranch string) ([]string, error) {
	var selectedActions []string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("🎉 Merge successful! Choose post-merge actions:").
				Description("Select additional actions to perform").
				Options(
					huh.NewOption("🚀 Push merged changes to origin", "push"),
					huh.NewOption("🗑️  Delete local feature branch", "delete_local"),
					huh.NewOption("🌐 Delete remote feature branch", "delete_remote"),
					huh.NewOption("🏷️  Create release tag", "create_tag"),
					huh.NewOption("📋 Generate merge summary", "generate_summary"),
				).
				Value(&selectedActions),
		),
	)

	if err := form.Run(); err != nil {
		// Check if user cancelled the operation
		if err.Error() == "user aborted" || err.Error() == "interrupt" {
			return nil, fmt.Errorf("operation cancelled by user")
		}
		return nil, fmt.Errorf("failed to show post-merge actions: %w", err)
	}

	return selectedActions, nil
}

// ShowMergeSuccess displays merge success message
func (c *Client) ShowMergeSuccess(sourceBranch, targetBranch string, strategy git.MergeStrategy) {
	message := fmt.Sprintf("🎉 Successfully merged '%s' into '%s' using %s",
		sourceBranch, targetBranch, strategy)
	c.ShowSuccess(message)
}

// ShowMergeCommandCopy displays the merge command for copying
func (c *Client) ShowMergeCommandCopy(sourceBranch, targetBranch string, strategy git.MergeStrategy) error {
	var command string

	switch strategy {
	case git.MergeStrategyFastForward:
		command = fmt.Sprintf("git checkout %s && git merge --ff-only %s", targetBranch, sourceBranch)
	case git.MergeStrategyMergeCommit:
		command = fmt.Sprintf("git checkout %s && git merge --no-ff %s", targetBranch, sourceBranch)
	case git.MergeStrategySquash:
		command = fmt.Sprintf("git checkout %s && git merge --squash %s && git commit", targetBranch, sourceBranch)
	case git.MergeStrategyRebase:
		command = fmt.Sprintf("git checkout %s && git rebase %s %s && git checkout %s && git merge --ff-only %s",
			sourceBranch, targetBranch, sourceBranch, targetBranch, sourceBranch)
	default:
		command = fmt.Sprintf("git checkout %s && git merge %s", targetBranch, sourceBranch)
	}

	if err := c.CopyToClipboard(command); err != nil {
		c.ShowError(fmt.Sprintf("Failed to copy command: %v", err))
		c.ShowInfo(fmt.Sprintf("Manual command: %s", command))
		return err
	}

	c.ShowSuccess("📋 Merge command copied to clipboard!")
	c.ShowInfo(fmt.Sprintf("Command: %s", command))
	return nil
}

// min helper function for integer minimum
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ShowHelp displays help information
func (c *Client) ShowHelp() {
	help := `
🤖 gcommit - AI-powered Git commit assistant

USAGE:
  gcommit [flags]

FLAGS:
  -d, --dry-run           Generate commit message without committing
  -i, --interactive       Interactive mode for reviewing messages (default true)
  -v, --verbose           Verbose output
  -h, --help              Show this help message

EXAMPLES:
  # Generate and commit with interactive review
  gcommit

  # Generate message without committing
  gcommit --dry-run

  # Non-interactive mode (auto-commit)
  gcommit --interactive=false

SETUP:
  1. Get a Google Gemini API key from https://makersuite.google.com/app/apikey
  2. Set the API key: export GEMINI_API_KEY=your-api-key
  3. Stage your changes: git add .
  4. Run gcommit

For more information, visit: https://github.com/yourusername/gcommit
`

	// Create dynamic box style with full terminal width
	termWidth := getTerminalWidth()
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primaryColor).
		Padding(1, 2).
		Margin(1, 0).
		Width(termWidth - 2) // Full width minus border

	fmt.Println(boxStyle.Render(strings.TrimSpace(help)))
}
