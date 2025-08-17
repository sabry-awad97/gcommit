package banner

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
)

// getTerminalWidth returns the terminal width, with a fallback to 80
func getTerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 80 // Fallback width
	}
	if width < 50 {
		return 50 // Minimum width for banner
	}
	return width
}

// DisplayMainBanner displays a beautiful ASCII banner for gcommit
func DisplayMainBanner() {
	bannerWidth := getTerminalWidth()
	// ASCII art for "gcommit"
	asciiArt := []string{
		"  __ _  ___ ___  _ __ ___  _ __ ___  (_) |_ ",
		" / _` |/ __/ _ \\| '_ ` _ \\| '_ ` _ \\ | | __|",
		"| (_| | (_| (_) | | | | | | | | | | | | |_ ",
		" \\__, |\\___\\___/|_| |_| |_|_| |_| |_|_|\\__|",
		" |___/                                    ",
	}

	// Calculate the maximum line width in the ASCII art using proper Unicode width
	maxLineWidth := 0
	for _, line := range asciiArt {
		lineWidth := runewidth.StringWidth(line)
		if lineWidth > maxLineWidth {
			maxLineWidth = lineWidth
		}
	}

	availableWidth := bannerWidth - 2 // Account for borders
	totalPadding := max(availableWidth-maxLineWidth, 0)
	sidePadding := totalPadding / 2

	// Colors
	borderColor := lipgloss.Color("#00D9FF")
	textColor := lipgloss.Color("#00FF87")

	// Create border line
	borderLine := strings.Repeat("─", bannerWidth-2)

	// Top border
	fmt.Printf("\n%s%s%s\n",
		lipgloss.NewStyle().Foreground(borderColor).Render("╭"),
		lipgloss.NewStyle().Foreground(borderColor).Render(borderLine),
		lipgloss.NewStyle().Foreground(borderColor).Render("╮"))

	// ASCII art lines
	for _, line := range asciiArt {
		visibleWidth := runewidth.StringWidth(line)
		leftPadding := sidePadding
		if visibleWidth < maxLineWidth {
			contentPadding := maxLineWidth - visibleWidth
			leftPadding += contentPadding / 2
		}

		rightPadding := max(availableWidth-leftPadding-visibleWidth, 0)

		fmt.Printf("%s%s%s%s%s\n",
			lipgloss.NewStyle().Foreground(borderColor).Render("│"),
			strings.Repeat(" ", leftPadding),
			lipgloss.NewStyle().Foreground(textColor).Bold(true).Render(line),
			strings.Repeat(" ", rightPadding),
			lipgloss.NewStyle().Foreground(borderColor).Render("│"))
	}

	// Subtitle
	subtitle := "🤖 AI-powered Git commit assistant"
	subtitleWidth := runewidth.StringWidth(subtitle)
	subtitlePadding := (availableWidth - subtitleWidth) / 2
	subtitleRightPadding := max(availableWidth-subtitlePadding-subtitleWidth, 0)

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
