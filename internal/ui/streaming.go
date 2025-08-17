package ui

import (
	"context"
	"fmt"
	"strings"

	"gcommit/internal/ai"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// StreamingModel represents the state of a streaming operation
type StreamingModel struct {
	spinner     spinner.Model
	content     strings.Builder
	viewport    viewport.Model
	isComplete  bool
	err         error
	title       string
	showSpinner bool
	width       int
}

// NewStreamingModel creates a new streaming model with dynamic width
func NewStreamingModel(title string, width int) StreamingModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	// Calculate optimal viewport dimensions for full terminal utilization
	// Account for borders (2), padding (2), and margins (2) = 6 total
	viewportWidth := max(width-6, 40) // Minimum 40 chars for readability

	// Create viewport for dynamic content display - start with minimal height
	vp := viewport.New(viewportWidth, 5) // Start small, will grow dynamically
	vp.Style = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(1)

	// Disable scrolling - we want to show full content
	vp.MouseWheelEnabled = false

	return StreamingModel{
		spinner:     s,
		viewport:    vp,
		title:       title,
		showSpinner: true,
		width:       width,
	}
}

// Init initializes the streaming model
func (m StreamingModel) Init() tea.Cmd {
	return m.spinner.Tick
}

// Update handles messages for the streaming model
func (m *StreamingModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var vpCmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Update model width and recalculate viewport dimensions
		m.width = msg.Width

		// Calculate optimal viewport width for full terminal utilization
		// Account for borders (2), padding (2), and margins (2) = 6 total
		viewportWidth := max(msg.Width-6, 40) // Minimum 40 chars for readability
		m.viewport.Width = viewportWidth

		// Recalculate height based on content and available space
		if m.content.Len() > 0 {
			content := strings.TrimSpace(m.content.String())

			// Apply intelligent text wrapping with new width
			wrappedContent := m.wrapContentForDisplay(content, viewportWidth)
			m.viewport.SetContent(wrappedContent)

			// Calculate optimal height based on wrapped content
			lines := strings.Split(wrappedContent, "\n")
			contentLines := len(lines)

			// Calculate height to show all content
			minHeight := 5
			maxHeight := min(msg.Height-10, 100)            // Leave space for UI elements, allow up to 100 lines
			optimalHeight := max(contentLines+4, minHeight) // +4 for padding and borders

			if optimalHeight > maxHeight {
				optimalHeight = maxHeight
			}

			m.viewport.Height = optimalHeight
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}

	case spinner.TickMsg:
		if m.showSpinner {
			m.spinner, cmd = m.spinner.Update(msg)
		}

	case StreamChunkMsg:
		m.content.WriteString(msg.Content)

		// Update viewport content with intelligent wrapping and markdown styling
		content := strings.TrimSpace(m.content.String()) // Clean up content

		// Apply intelligent text wrapping with current viewport width
		wrappedContent := m.wrapContentForDisplay(content, m.viewport.Width)
		m.viewport.SetContent(wrappedContent)

		// Dynamically adjust viewport height based on wrapped content
		lines := strings.Split(wrappedContent, "\n")
		contentLines := len(lines)

		// Calculate height to show all content (no scrolling needed)
		minHeight := 8
		maxHeight := 150                                // Allow very large height to show complete messages
		optimalHeight := max(contentLines+6, minHeight) // +6 for padding, borders, and spacing

		// Cap at reasonable maximum to prevent overwhelming terminal
		if optimalHeight > maxHeight {
			optimalHeight = maxHeight
		}

		// Always update height to show current content
		m.viewport.Height = optimalHeight

		if msg.IsComplete {
			m.isComplete = true
			m.showSpinner = false
		}
		if msg.Error != nil {
			m.err = msg.Error
			m.isComplete = true
			m.showSpinner = false
		}
	}

	return m, tea.Batch(cmd, vpCmd)
}

// View renders the streaming model
func (m StreamingModel) View() string {
	var b strings.Builder

	// Title with dynamic border width for full terminal utilization
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(0, 1).
		Width(m.width - 2) // Full terminal width minus border chars

	b.WriteString(titleStyle.Render(m.title))
	b.WriteString("\n\n")

	// Prepare content for viewport with intelligent wrapping
	content := strings.TrimSpace(m.content.String()) // Clean up any extra whitespace
	if m.err != nil {
		errorStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)
		content = errorStyle.Render(fmt.Sprintf("Error: %v", m.err))
		m.viewport.SetContent(content)
	} else if content == "" && m.showSpinner {
		content = m.spinner.View() + " Generating..."
		m.viewport.SetContent(content)
	} else if m.showSpinner && !m.isComplete {
		// Apply wrapping and styling to streaming content
		wrappedContent := m.wrapContentForDisplay(content, m.viewport.Width)
		displayContent := wrappedContent + " " + m.spinner.View()
		m.viewport.SetContent(displayContent)
	} else {
		// Final content - apply wrapping and styling
		wrappedContent := m.wrapContentForDisplay(content, m.viewport.Width)
		m.viewport.SetContent(wrappedContent)
	}

	// Render the viewport
	b.WriteString(m.viewport.View())

	// Status indicator
	if m.isComplete && m.err == nil {
		statusStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("46")).
			Bold(true)
		b.WriteString("\n" + statusStyle.Render("✓ Complete"))
	} else if m.err != nil {
		statusStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)
		b.WriteString("\n" + statusStyle.Render("✗ Failed"))
	}

	return b.String()
}

// wrapContentForDisplay wraps content with intelligent text wrapping and markdown preservation
func (m *StreamingModel) wrapContentForDisplay(content string, width int) string {
	// Apply intelligent text wrapping while preserving markdown
	wrappedContent := m.wrapTextWithMarkdown(content, width)

	// Apply styling to the wrapped content
	return m.styleMarkdownContent(wrappedContent)
}

// wrapTextWithMarkdown wraps text while preserving markdown formatting (streaming version)
func (m *StreamingModel) wrapTextWithMarkdown(text string, width int) string {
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
		if m.isSpecialFormattingLine(trimmedParagraph) {
			// For special lines, only wrap if they're extremely long
			if len(trimmedParagraph) <= width {
				wrappedParagraphs = append(wrappedParagraphs, originalParagraph)
				continue
			}
			// For very long special lines, wrap but preserve prefix
			wrapped := m.wrapSpecialLine(originalParagraph, width)
			wrappedParagraphs = append(wrappedParagraphs, wrapped)
			continue
		}

		// If paragraph fits within width, keep as is
		if len(trimmedParagraph) <= width {
			wrappedParagraphs = append(wrappedParagraphs, originalParagraph)
			continue
		}

		// Wrap long paragraphs with markdown awareness
		wrapped := m.wrapParagraphWithMarkdown(originalParagraph, width)
		wrappedParagraphs = append(wrappedParagraphs, wrapped)
	}

	return strings.Join(wrappedParagraphs, "\n")
}

// isSpecialFormattingLine checks if a line has special markdown formatting (streaming version)
func (m *StreamingModel) isSpecialFormattingLine(line string) bool {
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

// wrapSpecialLine wraps special formatting lines while preserving their prefix (streaming version)
func (m *StreamingModel) wrapSpecialLine(line string, width int) string {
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
	prefixWidth := len(prefix)
	contentWidth := width - prefixWidth

	if contentWidth < 10 {
		// If not enough space, return as is
		return line
	}

	// Wrap the content part
	wrappedContent := m.wrapParagraphWithMarkdown(content, contentWidth)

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

// wrapParagraphWithMarkdown wraps a paragraph while preserving inline markdown (streaming version)
func (m *StreamingModel) wrapParagraphWithMarkdown(paragraph string, width int) string {
	// Split into words while preserving markdown tokens
	words := m.splitWordsWithMarkdown(paragraph)
	if len(words) == 0 {
		return paragraph
	}

	var lines []string
	var currentLine strings.Builder

	for _, word := range words {
		// Calculate visual width (important for styled text)
		currentLineWidth := len(currentLine.String())
		wordWidth := len(word)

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

// splitWordsWithMarkdown splits text into words while keeping markdown tokens intact (streaming version)
func (m *StreamingModel) splitWordsWithMarkdown(text string) []string {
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

// styleMarkdownContent applies styling to markdown-like content
func (m *StreamingModel) styleMarkdownContent(content string) string {
	lines := strings.Split(content, "\n")
	var styledLines []string

	for _, line := range lines {
		styledLine := m.styleLine(line)
		styledLines = append(styledLines, styledLine)
	}

	return strings.Join(styledLines, "\n")
}

// styleLine applies styling to a single line based on markdown patterns
func (m *StreamingModel) styleLine(line string) string {
	// Don't trim the line - preserve all whitespace for alignment
	trimmed := strings.TrimSpace(line)

	// Headers (# ## ###)
	if strings.HasPrefix(trimmed, "# ") {
		headerStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("86")).
			Bold(true)
		return headerStyle.Render(line)
	}
	if strings.HasPrefix(trimmed, "## ") {
		headerStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("33")).
			Bold(true)
		return headerStyle.Render(line)
	}
	if strings.HasPrefix(trimmed, "### ") {
		headerStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("39")).
			Bold(true)
		return headerStyle.Render(line)
	}

	// Process inline markdown styling
	result := line

	// Bold text (**text**) - highlight only the text between ** markers
	if strings.Contains(result, "**") {
		boldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("220"))

		// Process all **text** patterns in the line
		for {
			start := strings.Index(result, "**")
			if start == -1 {
				break
			}

			end := strings.Index(result[start+2:], "**")
			if end == -1 {
				break
			}
			end += start + 2

			// Extract the text between ** markers
			boldText := result[start+2 : end]
			styledText := boldStyle.Render(boldText)

			// Replace **text** with styled text
			result = result[:start] + styledText + result[end+2:]
		}
	}

	// Inline code (`code`) - highlight only the text between ` markers
	if strings.Contains(result, "`") {
		codeStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("203")).
			Background(lipgloss.Color("235"))

		// Process all `code` patterns in the line
		for {
			start := strings.Index(result, "`")
			if start == -1 {
				break
			}

			end := strings.Index(result[start+1:], "`")
			if end == -1 {
				break
			}
			end += start + 1

			// Extract the text between ` markers
			codeText := result[start+1 : end]
			styledText := codeStyle.Render(codeText)

			// Replace `code` with styled text
			result = result[:start] + styledText + result[end+1:]
		}
	}

	// If we processed inline styles, return the result
	if result != line {
		return result
	}

	// List items (- or * or •) - preserve exact spacing
	if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "• ") {
		listStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("75"))
		bulletStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Bold(true)

		// Find the position of the bullet in the original line
		var bulletPos int
		var bulletChar string
		if pos := strings.Index(line, "- "); pos != -1 {
			bulletPos = pos
			bulletChar = "- "
		} else if pos := strings.Index(line, "* "); pos != -1 {
			bulletPos = pos
			bulletChar = "* "
		} else if pos := strings.Index(line, "• "); pos != -1 {
			bulletPos = pos
			bulletChar = "• "
		}

		// Preserve exact indentation and replace bullet
		prefix := line[:bulletPos]
		content := line[bulletPos+len(bulletChar):]
		return prefix + bulletStyle.Render("•") + " " + listStyle.Render(content)
	}

	// Code blocks (```)
	if strings.HasPrefix(trimmed, "```") {
		codeStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Background(lipgloss.Color("235"))
		return codeStyle.Render(line)
	}

	// Blockquotes (>) - preserve alignment
	if strings.HasPrefix(trimmed, "> ") {
		quoteStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Italic(true)
		return quoteStyle.Render(line)
	}

	// Special pipe characters for blockquotes - preserve exactly
	if strings.Contains(line, "│") {
		pipeStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))
		return pipeStyle.Render(line)
	}

	// Commit type styling (feat:, fix:, etc.) - style different parts with different colors
	if strings.Contains(result, "feat(") || strings.Contains(result, "fix(") || strings.Contains(result, "refactor(") {
		typeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true)  // Yellow for type
		scopeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("75")).Bold(true)  // Cyan for scope
		colonStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true) // Yellow for colon

		// Find the commit type pattern and style different parts
		patterns := []string{"feat(", "fix(", "refactor(", "docs(", "style(", "test(", "chore("}
		for _, pattern := range patterns {
			if strings.Contains(result, pattern) {
				// Find the end of the commit type (usually ends with ": ")
				start := strings.Index(result, pattern)
				if start != -1 {
					// Look for the end of the commit type (colon followed by space)
					colonPos := strings.Index(result[start:], ": ")
					if colonPos != -1 {
						end := start + colonPos + 1 // Include the colon

						// Extract different parts
						typeEnd := start + len(pattern) - 1                    // End of "feat"
						scopeStart := start + len(pattern)                     // Start of scope after "("
						scopeEnd := start + strings.Index(result[start:], ")") // End of scope

						typePart := result[start:typeEnd]        // "feat"
						openParen := "("                         // "("
						scopePart := result[scopeStart:scopeEnd] // "ui"
						closeParen := ")"                        // ")"
						colonPart := ":"                         // ":"

						// Style each part differently
						styledType := typeStyle.Render(typePart)
						styledOpenParen := typeStyle.Render(openParen)
						styledScope := scopeStyle.Render(scopePart)
						styledCloseParen := typeStyle.Render(closeParen)
						styledColon := colonStyle.Render(colonPart)

						// Reconstruct the styled commit type
						styledCommitType := styledType + styledOpenParen + styledScope + styledCloseParen + styledColon
						result = result[:start] + styledCommitType + result[end:]
						break
					}
				}
			}
		}
	}

	// Lines with emojis - style only if they start with emojis
	if strings.HasPrefix(strings.TrimSpace(result), "✨") ||
		strings.HasPrefix(strings.TrimSpace(result), "🔧") ||
		strings.HasPrefix(strings.TrimSpace(result), "📄") {
		emojiStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true)
		return emojiStyle.Render(result)
	}

	// If we processed any styling, return the result
	if result != line {
		return result
	}

	// Default styling - return line as-is to preserve spacing
	return line
}

// styleMarkdownContentStatic applies styling to markdown-like content (static version)
func styleMarkdownContentStatic(content string) string {
	lines := strings.Split(content, "\n")
	var styledLines []string

	for _, line := range lines {
		styledLine := styleLineStatic(line)
		styledLines = append(styledLines, styledLine)
	}

	return strings.Join(styledLines, "\n")
}

// styleLineStatic applies styling to a single line based on markdown patterns (static version)
func styleLineStatic(line string) string {
	// Don't trim the line - preserve all whitespace for alignment
	trimmed := strings.TrimSpace(line)

	// Headers (# ## ###)
	if strings.HasPrefix(trimmed, "# ") {
		headerStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("86")).
			Bold(true)
		return headerStyle.Render(line)
	}
	if strings.HasPrefix(trimmed, "## ") {
		headerStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("33")).
			Bold(true)
		return headerStyle.Render(line)
	}
	if strings.HasPrefix(trimmed, "### ") {
		headerStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("39")).
			Bold(true)
		return headerStyle.Render(line)
	}

	// Process inline markdown styling
	result := line

	// Bold text (**text**) - highlight only the text between ** markers
	if strings.Contains(result, "**") {
		boldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("220"))

		// Process all **text** patterns in the line
		for {
			start := strings.Index(result, "**")
			if start == -1 {
				break
			}

			end := strings.Index(result[start+2:], "**")
			if end == -1 {
				break
			}
			end += start + 2

			// Extract the text between ** markers
			boldText := result[start+2 : end]
			styledText := boldStyle.Render(boldText)

			// Replace **text** with styled text
			result = result[:start] + styledText + result[end+2:]
		}
	}

	// Inline code (`code`) - highlight only the text between ` markers
	if strings.Contains(result, "`") {
		codeStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("203")).
			Background(lipgloss.Color("235"))

		// Process all `code` patterns in the line
		for {
			start := strings.Index(result, "`")
			if start == -1 {
				break
			}

			end := strings.Index(result[start+1:], "`")
			if end == -1 {
				break
			}
			end += start + 1

			// Extract the text between ` markers
			codeText := result[start+1 : end]
			styledText := codeStyle.Render(codeText)

			// Replace `code` with styled text
			result = result[:start] + styledText + result[end+1:]
		}
	}

	// If we processed inline styles, return the result
	if result != line {
		return result
	}

	// List items (- or * or •) - preserve exact spacing
	if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "• ") {
		listStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("75"))
		bulletStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Bold(true)

		// Find the position of the bullet in the original line
		var bulletPos int
		var bulletChar string
		if pos := strings.Index(line, "- "); pos != -1 {
			bulletPos = pos
			bulletChar = "- "
		} else if pos := strings.Index(line, "* "); pos != -1 {
			bulletPos = pos
			bulletChar = "* "
		} else if pos := strings.Index(line, "• "); pos != -1 {
			bulletPos = pos
			bulletChar = "• "
		}

		// Preserve exact indentation and replace bullet
		prefix := line[:bulletPos]
		content := line[bulletPos+len(bulletChar):]
		return prefix + bulletStyle.Render("•") + " " + listStyle.Render(content)
	}

	// Code blocks (```)
	if strings.HasPrefix(trimmed, "```") {
		codeStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Background(lipgloss.Color("235"))
		return codeStyle.Render(line)
	}

	// Blockquotes (>) - preserve alignment
	if strings.HasPrefix(trimmed, "> ") {
		quoteStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Italic(true)
		return quoteStyle.Render(line)
	}

	// Special pipe characters for blockquotes - preserve exactly
	if strings.Contains(line, "│") {
		pipeStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))
		return pipeStyle.Render(line)
	}

	// Commit type styling (feat:, fix:, etc.) - style different parts with different colors
	if strings.Contains(result, "feat(") || strings.Contains(result, "fix(") || strings.Contains(result, "refactor(") {
		typeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true)  // Yellow for type
		scopeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("75")).Bold(true)  // Cyan for scope
		colonStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true) // Yellow for colon

		// Find the commit type pattern and style different parts
		patterns := []string{"feat(", "fix(", "refactor(", "docs(", "style(", "test(", "chore("}
		for _, pattern := range patterns {
			if strings.Contains(result, pattern) {
				// Find the end of the commit type (usually ends with ": ")
				start := strings.Index(result, pattern)
				if start != -1 {
					// Look for the end of the commit type (colon followed by space)
					colonPos := strings.Index(result[start:], ": ")
					if colonPos != -1 {
						end := start + colonPos + 1 // Include the colon

						// Extract different parts
						typeEnd := start + len(pattern) - 1                    // End of "feat"
						scopeStart := start + len(pattern)                     // Start of scope after "("
						scopeEnd := start + strings.Index(result[start:], ")") // End of scope

						typePart := result[start:typeEnd]        // "feat"
						openParen := "("                         // "("
						scopePart := result[scopeStart:scopeEnd] // "ui"
						closeParen := ")"                        // ")"
						colonPart := ":"                         // ":"

						// Style each part differently
						styledType := typeStyle.Render(typePart)
						styledOpenParen := typeStyle.Render(openParen)
						styledScope := scopeStyle.Render(scopePart)
						styledCloseParen := typeStyle.Render(closeParen)
						styledColon := colonStyle.Render(colonPart)

						// Reconstruct the styled commit type
						styledCommitType := styledType + styledOpenParen + styledScope + styledCloseParen + styledColon
						result = result[:start] + styledCommitType + result[end:]
						break
					}
				}
			}
		}
	}

	// Lines with emojis - style only if they start with emojis
	if strings.HasPrefix(strings.TrimSpace(result), "✨") ||
		strings.HasPrefix(strings.TrimSpace(result), "🔧") ||
		strings.HasPrefix(strings.TrimSpace(result), "📄") {
		emojiStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true)
		return emojiStyle.Render(result)
	}

	// If we processed any styling, return the result
	if result != line {
		return result
	}

	// Default styling - return line as-is to preserve spacing
	return line
}

// wrapTextWithMarkdownStatic wraps text while preserving markdown formatting (static version)
func wrapTextWithMarkdownStatic(text string, width int) string {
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
		if isSpecialFormattingLineStatic(trimmedParagraph) {
			// For special lines, only wrap if they're extremely long
			if len(trimmedParagraph) <= width {
				wrappedParagraphs = append(wrappedParagraphs, originalParagraph)
				continue
			}
			// For very long special lines, wrap but preserve prefix
			wrapped := wrapSpecialLineStatic(originalParagraph, width)
			wrappedParagraphs = append(wrappedParagraphs, wrapped)
			continue
		}

		// If paragraph fits within width, keep as is
		if len(trimmedParagraph) <= width {
			wrappedParagraphs = append(wrappedParagraphs, originalParagraph)
			continue
		}

		// Wrap long paragraphs with markdown awareness
		wrapped := wrapParagraphWithMarkdownStatic(originalParagraph, width)
		wrappedParagraphs = append(wrappedParagraphs, wrapped)
	}

	return strings.Join(wrappedParagraphs, "\n")
}

// isSpecialFormattingLineStatic checks if a line has special markdown formatting (static version)
func isSpecialFormattingLineStatic(line string) bool {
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

// wrapSpecialLineStatic wraps special formatting lines while preserving their prefix (static version)
func wrapSpecialLineStatic(line string, width int) string {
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
	prefixWidth := len(prefix)
	contentWidth := width - prefixWidth

	if contentWidth < 10 {
		// If not enough space, return as is
		return line
	}

	// Wrap the content part
	wrappedContent := wrapParagraphWithMarkdownStatic(content, contentWidth)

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

// wrapParagraphWithMarkdownStatic wraps a paragraph while preserving inline markdown (static version)
func wrapParagraphWithMarkdownStatic(paragraph string, width int) string {
	// Split into words while preserving markdown tokens
	words := splitWordsWithMarkdownStatic(paragraph)
	if len(words) == 0 {
		return paragraph
	}

	var lines []string
	var currentLine strings.Builder

	for _, word := range words {
		// Calculate visual width (important for styled text)
		currentLineWidth := len(currentLine.String())
		wordWidth := len(word)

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

// splitWordsWithMarkdownStatic splits text into words while keeping markdown tokens intact (static version)
func splitWordsWithMarkdownStatic(text string) []string {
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

// ScrollableMessageModel is a model for displaying a static message in a scrollable viewport
type ScrollableMessageModel struct {
	viewport viewport.Model
	message  string
	width    int
}

// NewScrollableMessageModel creates a new message model that shows full content with intelligent wrapping
func NewScrollableMessageModel(message string, width int) ScrollableMessageModel {
	// Calculate optimal viewport dimensions for full terminal utilization
	viewportWidth := max(width-6, 40) // Account for borders, padding, margins

	// Create viewport to display full content
	vp := viewport.New(viewportWidth, 5) // Start small, will be resized
	vp.Style = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(1)

	// Disable scrolling - we want to show full content
	vp.MouseWheelEnabled = false

	// Apply intelligent text wrapping and styling
	cleanMessage := strings.TrimSpace(message)
	wrappedMessage := wrapTextWithMarkdownStatic(cleanMessage, viewportWidth)
	styledMessage := styleMarkdownContentStatic(wrappedMessage)
	vp.SetContent(styledMessage)

	// Calculate optimal height to show all wrapped content
	lines := strings.Split(styledMessage, "\n")
	optimalHeight := max(len(lines)+4, 8) // +4 for padding and borders
	if optimalHeight > 100 {
		optimalHeight = 100 // Cap at reasonable maximum
	}
	vp.Height = optimalHeight

	return ScrollableMessageModel{
		viewport: vp,
		message:  message,
		width:    width,
	}
}

// Init initializes the scrollable message model
func (m ScrollableMessageModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the scrollable message model
func (m *ScrollableMessageModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Update model width and recalculate viewport dimensions
		m.width = msg.Width

		// Calculate optimal viewport width for full terminal utilization
		viewportWidth := max(msg.Width-6, 40) // Account for borders, padding, margins
		m.viewport.Width = viewportWidth

		// Re-wrap content with new width and update viewport
		cleanMessage := strings.TrimSpace(m.message)
		wrappedMessage := wrapTextWithMarkdownStatic(cleanMessage, viewportWidth)
		styledMessage := styleMarkdownContentStatic(wrappedMessage)
		m.viewport.SetContent(styledMessage)

		// Recalculate height based on re-wrapped content and terminal size
		lines := strings.Split(styledMessage, "\n")
		maxHeight := min(msg.Height-8, 100)   // Allow much larger height
		optimalHeight := max(len(lines)+4, 8) // +4 for padding and borders
		if optimalHeight > maxHeight {
			optimalHeight = maxHeight
		}
		m.viewport.Height = optimalHeight

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		}
	}

	return m, cmd
}

// View renders the scrollable message model
func (m ScrollableMessageModel) View() string {
	var b strings.Builder

	// Title with dynamic border width for full terminal utilization
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(0, 1).
		Width(m.width - 2) // Full terminal width minus border chars

	b.WriteString(titleStyle.Render("📄 Commit Message Viewer"))
	b.WriteString("\n\n")

	// Render the viewport
	b.WriteString(m.viewport.View())

	// Help text
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Italic(true).
		Border(lipgloss.NormalBorder(), true, false, false, false).
		BorderForeground(lipgloss.Color("240")).
		Padding(0, 1)

	b.WriteString("\n" + helpStyle.Render("💡 Press q/Esc/Ctrl+C to close"))

	return b.String()
}

// StreamChunkMsg represents a streaming chunk message
type StreamChunkMsg struct {
	Content    string
	IsComplete bool
	Error      error
}

// StreamCommitMessage displays a streaming commit message generation
func (c *Client) StreamCommitMessage(ctx context.Context, provider ai.Provider, prompt string) (string, error) {
	stream, err := provider.StreamCommitMessage(prompt)
	if err != nil {
		return "", fmt.Errorf("failed to start streaming: %w", err)
	}

	model := NewStreamingModel("🤖 Generating Commit Message", getTerminalWidth())

	program := tea.NewProgram(&model)

	// Start the streaming in a goroutine with proper cleanup
	go func() {
		defer func() {
			// Ensure we drain the channel to prevent goroutine leaks
			for range stream {
				// Drain remaining chunks
			}
		}()

		for {
			select {
			case <-ctx.Done():
				program.Quit()
				return
			case chunk, ok := <-stream:
				if !ok {
					program.Quit()
					return
				}

				program.Send(StreamChunkMsg{
					Content:    chunk.Content,
					IsComplete: chunk.IsComplete,
					Error:      chunk.Error,
				})

				if chunk.IsComplete {
					program.Quit()
					return
				}
			}
		}
	}()

	finalModel, err := program.Run()
	if err != nil {
		return "", fmt.Errorf("failed to run streaming UI: %w", err)
	}

	streamingModel, ok := finalModel.(*StreamingModel)
	if !ok {
		return "", fmt.Errorf("unexpected model type")
	}

	if streamingModel.err != nil {
		return "", streamingModel.err
	}

	return streamingModel.content.String(), nil
}

// StreamBranchSuggestions displays streaming branch suggestions
func (c *Client) StreamBranchSuggestions(ctx context.Context, provider ai.Provider, commitMessage string, changedFiles []string, currentBranch string) (string, error) {
	stream, err := provider.StreamBranchSuggestions(commitMessage, changedFiles, currentBranch)
	if err != nil {
		return "", fmt.Errorf("failed to start streaming: %w", err)
	}

	model := NewStreamingModel("🌿 Generating Branch Suggestions", getTerminalWidth())

	program := tea.NewProgram(&model)

	// Start the streaming in a goroutine with proper cleanup
	go func() {
		defer func() {
			// Ensure we drain the channel to prevent goroutine leaks
			for range stream {
				// Drain remaining chunks
			}
		}()

		for {
			select {
			case <-ctx.Done():
				program.Quit()
				return
			case chunk, ok := <-stream:
				if !ok {
					program.Quit()
					return
				}

				program.Send(StreamChunkMsg{
					Content:    chunk.Content,
					IsComplete: chunk.IsComplete,
					Error:      chunk.Error,
				})

				if chunk.IsComplete {
					program.Quit()
					return
				}
			}
		}
	}()

	finalModel, err := program.Run()
	if err != nil {
		return "", fmt.Errorf("failed to run streaming UI: %w", err)
	}

	streamingModel, ok := finalModel.(*StreamingModel)
	if !ok {
		return "", fmt.Errorf("unexpected model type")
	}

	if streamingModel.err != nil {
		return "", streamingModel.err
	}

	return streamingModel.content.String(), nil
}

// StreamMergeMessage displays streaming merge message generation
func (c *Client) StreamMergeMessage(ctx context.Context, provider ai.Provider, sourceBranch, targetBranch string, changedFiles []string, commitsAhead int) (string, error) {
	stream, err := provider.StreamMergeMessage(sourceBranch, targetBranch, changedFiles, commitsAhead)
	if err != nil {
		return "", fmt.Errorf("failed to start streaming: %w", err)
	}

	model := NewStreamingModel("🔀 Generating Merge Message", getTerminalWidth())

	program := tea.NewProgram(&model)

	// Start the streaming in a goroutine with proper cleanup
	go func() {
		defer func() {
			// Ensure we drain the channel to prevent goroutine leaks
			for range stream {
				// Drain remaining chunks
			}
		}()

		for {
			select {
			case <-ctx.Done():
				program.Quit()
				return
			case chunk, ok := <-stream:
				if !ok {
					program.Quit()
					return
				}

				program.Send(StreamChunkMsg{
					Content:    chunk.Content,
					IsComplete: chunk.IsComplete,
					Error:      chunk.Error,
				})

				if chunk.IsComplete {
					program.Quit()
					return
				}
			}
		}
	}()

	finalModel, err := program.Run()
	if err != nil {
		return "", fmt.Errorf("failed to run streaming UI: %w", err)
	}

	streamingModel, ok := finalModel.(*StreamingModel)
	if !ok {
		return "", fmt.Errorf("unexpected model type")
	}

	if streamingModel.err != nil {
		return "", streamingModel.err
	}

	return streamingModel.content.String(), nil
}
