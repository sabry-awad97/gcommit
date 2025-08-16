package banner

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	BannerWidth = 80
)

// DisplayMainBanner displays a beautiful ASCII banner for gcommit
func DisplayMainBanner() {
	// ASCII art for "gcommit"
	asciiArt := []string{
		"  __ _  ___ ___  _ __ ___  _ __ ___  (_) |_ ",
		" / _` |/ __/ _ \\| '_ ` _ \\| '_ ` _ \\ | | __|",
		"| (_| | (_| (_) | | | | | | | | | | | | |_ ",
		" \\__, |\\___\\___/|_| |_| |_|_| |_| |_|_|\\__|",
		" |___/                                    ",
	}

	// Calculate the maximum line width in the ASCII art
	maxLineWidth := 0
	for _, line := range asciiArt {
		if len(line) > maxLineWidth {
			maxLineWidth = len(line)
		}
	}

	availableWidth := BannerWidth - 2 // Account for borders
	totalPadding := availableWidth - maxLineWidth
	if totalPadding < 0 {
		totalPadding = 0
	}
	sidePadding := totalPadding / 2

	// Colors
	borderColor := lipgloss.Color("#00D9FF")
	textColor := lipgloss.Color("#00FF87")

	// Create border line
	borderLine := strings.Repeat("─", BannerWidth-2)

	// Top border
	fmt.Printf("\n%s%s%s\n",
		lipgloss.NewStyle().Foreground(borderColor).Render("╭"),
		lipgloss.NewStyle().Foreground(borderColor).Render(borderLine),
		lipgloss.NewStyle().Foreground(borderColor).Render("╮"))

	// ASCII art lines
	for _, line := range asciiArt {
		visibleWidth := len(line)
		leftPadding := sidePadding
		if visibleWidth < maxLineWidth {
			contentPadding := maxLineWidth - visibleWidth
			leftPadding += contentPadding / 2
		}

		rightPadding := availableWidth - leftPadding - visibleWidth
		if rightPadding < 0 {
			rightPadding = 0
		}

		fmt.Printf("%s%s%s%s%s\n",
			lipgloss.NewStyle().Foreground(borderColor).Render("│"),
			strings.Repeat(" ", leftPadding),
			lipgloss.NewStyle().Foreground(textColor).Bold(true).Render(line),
			strings.Repeat(" ", rightPadding),
			lipgloss.NewStyle().Foreground(borderColor).Render("│"))
	}

	// Subtitle
	subtitle := "🤖 AI-powered Git commit assistant"
	subtitleWidth := len(subtitle)
	subtitlePadding := (availableWidth - subtitleWidth) / 2
	subtitleRightPadding := availableWidth - subtitlePadding - subtitleWidth
	if subtitleRightPadding < 0 {
		subtitleRightPadding = 0
	}

	fmt.Printf("%s%s%s%s%s\n",
		lipgloss.NewStyle().Foreground(borderColor).Render("│"),
		strings.Repeat(" ", subtitlePadding),
		lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD700")).Render(subtitle),
		strings.Repeat(" ", subtitleRightPadding),
		lipgloss.NewStyle().Foreground(borderColor).Render("│"))

	// Bottom border
	fmt.Printf("%s%s%s\n\n",
		lipgloss.NewStyle().Foreground(borderColor).Render("╰"),
		lipgloss.NewStyle().Foreground(borderColor).Render(borderLine),
		lipgloss.NewStyle().Foreground(borderColor).Render("╯"))
}

// DisplayCompactBanner displays a smaller banner for quick operations
func DisplayCompactBanner() {
	textColor := lipgloss.Color("#00FF87")

	banner := "🤖 gcommit - AI-powered Git commit assistant"

	fmt.Printf("%s\n\n",
		lipgloss.NewStyle().Foreground(textColor).Bold(true).Render(banner))
}
