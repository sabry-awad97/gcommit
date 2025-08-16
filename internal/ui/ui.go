package ui

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"gcommit/internal/git"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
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

	commitMessageStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Padding(1, 2).
				Margin(1, 0).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(primaryColor)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(1, 2).
			Margin(1, 0)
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
	// Display the multi-line commit message properly
	maxWidth := 80 // Wider box for better readability
	parsedMessage := c.parseMarkdown(message)
	wrappedMessage := wrapText(parsedMessage, maxWidth)
	formatted := commitMessageStyle.Render(wrappedMessage)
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
		if strings.HasPrefix(strings.TrimSpace(line), ">") {
			quotedText := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), ">"))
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

// wrapText wraps text to fit within specified width while preserving existing newlines
func wrapText(text string, width int) string {
	// Split by existing newlines first to preserve structure
	paragraphs := strings.Split(text, "\n")
	var wrappedParagraphs []string

	for _, paragraph := range paragraphs {
		paragraph = strings.TrimSpace(paragraph)

		// Empty lines should be preserved
		if paragraph == "" {
			wrappedParagraphs = append(wrappedParagraphs, "")
			continue
		}

		// If paragraph fits within width, keep as is
		if len(paragraph) <= width {
			wrappedParagraphs = append(wrappedParagraphs, paragraph)
			continue
		}

		// Wrap long paragraphs
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			wrappedParagraphs = append(wrappedParagraphs, paragraph)
			continue
		}

		var lines []string
		var currentLine strings.Builder

		for _, word := range words {
			// If adding this word would exceed width, start new line
			if currentLine.Len() > 0 && currentLine.Len()+1+len(word) > width {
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

		wrappedParagraphs = append(wrappedParagraphs, strings.Join(lines, "\n"))
	}

	return strings.Join(wrappedParagraphs, "\n")
}

// ShowSpinner displays a spinner with a message
func (c *Client) ShowSpinner(message string) {
	c.spinner.Start(message)
}

// HideSpinner hides the spinner
func (c *Client) HideSpinner() {
	c.spinner.Stop()
}

// ReviewCommitMessage allows the user to review and potentially edit the commit message
func (c *Client) ReviewCommitMessage(message string) (string, string, bool, error) {
	c.HideSpinner()

	var action string
	var editedMessage string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("What would you like to do with this commit message?").
				Options(
					huh.NewOption("✅ Use as-is", "use"),
					huh.NewOption("✏️  Edit message", "edit"),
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
	case "edit":
		editForm := huh.NewForm(
			huh.NewGroup(
				huh.NewText().
					Title("Edit your commit message:").
					Value(&editedMessage).
					Placeholder(message),
			),
		)

		if err := editForm.Run(); err != nil {
			return "", "", false, fmt.Errorf("failed to show edit form: %w", err)
		}

		if strings.TrimSpace(editedMessage) == "" {
			editedMessage = message
		}

		return editedMessage, "", true, nil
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
		return false, fmt.Errorf("failed to show confirmation: %w", err)
	}

	return confirm, nil
}

// Spinner represents a loading spinner
type Spinner struct {
	message string
	active  bool
	done    chan bool
}

// NewSpinner creates a new spinner
func NewSpinner() *Spinner {
	return &Spinner{
		done: make(chan bool),
	}
}

// Start starts the spinner with a message
func (s *Spinner) Start(message string) {
	if s.active {
		return
	}

	s.message = message
	s.active = true

	go s.spin()
}

// Stop stops the spinner
func (s *Spinner) Stop() {
	if !s.active {
		return
	}

	s.active = false
	s.done <- true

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
			if s.active {
				frame := frames[i%len(frames)]
				fmt.Printf("\r%s %s %s",
					lipgloss.NewStyle().Foreground(primaryColor).Render(frame),
					s.message,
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

	content := boxStyle.Render(message)
	fmt.Println(content)

	if c.verbose && len(stagedFiles) <= 10 {
		c.ShowVerboseInfo("Staged files:")
		for _, file := range stagedFiles {
			fmt.Printf("  • %s\n", file)
		}
	}
}

// ShowHelp displays help information
func (c *Client) ShowHelp() {
	help := `
🤖 gcommit - AI-powered Git commit assistant

USAGE:
  gcommit [flags]

FLAGS:
  -k, --api-key string     Google Gemini API key (or set GEMINI_API_KEY env var)
  -d, --dry-run           Generate commit message without committing
  -i, --interactive       Interactive mode for reviewing messages (default true)
  -v, --verbose           Verbose output
  -h, --help              Show this help message

EXAMPLES:
  # Generate and commit with interactive review
  gcommit

  # Generate message without committing
  gcommit --dry-run

  # Use specific API key
  gcommit --api-key your-gemini-api-key

  # Non-interactive mode (auto-commit)
  gcommit --interactive=false

SETUP:
  1. Get a Google Gemini API key from https://makersuite.google.com/app/apikey
  2. Set the API key: export GEMINI_API_KEY=your-api-key
  3. Stage your changes: git add .
  4. Run gcommit

For more information, visit: https://github.com/yourusername/gcommit
`

	fmt.Println(boxStyle.Render(strings.TrimSpace(help)))
}
