package ui

import (
	"context"
	"fmt"
	"strings"

	"gcommit/internal/ai"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// StreamingModel represents the state of a streaming operation
type StreamingModel struct {
	spinner     spinner.Model
	content     strings.Builder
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

	return StreamingModel{
		spinner:     s,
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

	switch msg := msg.(type) {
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

	return m, cmd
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

	// Content area
	contentStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(1).
		Width(m.width - 4).
		Height(5)

	content := m.content.String()
	if m.err != nil {
		errorStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)
		content = errorStyle.Render(fmt.Sprintf("Error: %v", m.err))
	} else if content == "" && m.showSpinner {
		content = m.spinner.View() + " Generating..."
	} else if m.showSpinner && !m.isComplete {
		content += " " + m.spinner.View()
	}

	b.WriteString(contentStyle.Render(content))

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
