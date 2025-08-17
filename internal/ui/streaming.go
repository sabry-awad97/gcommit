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

// NewStreamingModel creates a new streaming model
func NewStreamingModel(title string, width int) StreamingModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	// Create viewport for dynamic content display - start with minimal height
	vp := viewport.New(width-4, 5) // Start small, will grow dynamically, less padding for more width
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
		// Update viewport size when window changes
		m.viewport.Width = msg.Width - 4
		m.width = msg.Width

		// Recalculate height based on content
		if m.content.Len() > 0 {
			content := strings.TrimSpace(m.content.String())
			lines := strings.Split(content, "\n")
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

		// Update viewport content with markdown styling
		content := strings.TrimSpace(m.content.String()) // Clean up content
		styledContent := m.styleMarkdownContent(content)
		m.viewport.SetContent(styledContent)

		// Dynamically adjust viewport height to show complete content
		lines := strings.Split(content, "\n")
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

	// Title with border
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(0, 1).
		Width(m.width - 4)

	b.WriteString(titleStyle.Render(m.title))
	b.WriteString("\n\n")

	// Prepare content for viewport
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
		styledContent := m.styleMarkdownContent(content)
		displayContent := styledContent + " " + m.spinner.View()
		m.viewport.SetContent(displayContent)
	} else {
		// Final content - apply styling
		styledContent := m.styleMarkdownContent(content)
		m.viewport.SetContent(styledContent)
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

// ScrollableMessageModel is a model for displaying a static message in a scrollable viewport
type ScrollableMessageModel struct {
	viewport viewport.Model
	message  string
	width    int
}

// NewScrollableMessageModel creates a new message model that shows full content
func NewScrollableMessageModel(message string, width int) ScrollableMessageModel {
	// Create viewport to display full content
	vp := viewport.New(width-4, 5) // Start small, will be resized, less padding for more width
	vp.Style = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(1)

	// Disable scrolling - we want to show full content
	vp.MouseWheelEnabled = false

	// Set the content with styling
	cleanMessage := strings.TrimSpace(message)
	styledMessage := styleMarkdownContentStatic(cleanMessage)
	vp.SetContent(styledMessage)

	// Calculate optimal height to show all content
	lines := strings.Split(strings.TrimSpace(message), "\n")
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
		// Update viewport size when window changes
		m.viewport.Width = msg.Width - 4
		m.width = msg.Width

		// Recalculate height based on content and terminal size
		lines := strings.Split(strings.TrimSpace(m.message), "\n")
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

	// Title
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(0, 1).
		Width(m.width - 4)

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
