package ignore

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// Parser handles .gcommitignore file parsing and pattern matching
type Parser struct {
	patterns []string
}

// New creates a new ignore parser
func New() *Parser {
	return &Parser{
		patterns: make([]string, 0),
	}
}

// LoadFromRepo loads .gcommitignore patterns from the repository root
func (p *Parser) LoadFromRepo(repoRoot string) error {
	ignorePath := filepath.Join(repoRoot, ".gcommitignore")

	// Check if .gcommitignore exists
	if _, err := os.Stat(ignorePath); os.IsNotExist(err) {
		// No .gcommitignore file, nothing to load
		return nil
	}

	return p.LoadFromFile(ignorePath)
}

// LoadFromFile loads ignore patterns from a specific file
func (p *Parser) LoadFromFile(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		p.patterns = append(p.patterns, line)
	}

	return scanner.Err()
}

// ShouldIgnore checks if a file path should be ignored based on loaded patterns
func (p *Parser) ShouldIgnore(filePath string) bool {
	for _, pattern := range p.patterns {
		if p.matchPattern(pattern, filePath) {
			return true
		}
	}
	return false
}

// FilterFiles filters a list of file paths, removing ignored ones
func (p *Parser) FilterFiles(files []string) []string {
	var filtered []string
	for _, file := range files {
		if !p.ShouldIgnore(file) {
			filtered = append(filtered, file)
		}
	}
	return filtered
}

// matchPattern checks if a file path matches an ignore pattern
func (p *Parser) matchPattern(pattern, filePath string) bool {
	// Normalize paths
	pattern = filepath.ToSlash(pattern)
	filePath = filepath.ToSlash(filePath)

	// Handle different pattern types
	switch {
	case strings.HasSuffix(pattern, "/"):
		// Directory pattern - match if file is in this directory
		return strings.HasPrefix(filePath, pattern) || strings.HasPrefix(filePath, strings.TrimSuffix(pattern, "/")+"/")

	case strings.Contains(pattern, "/"):
		// Path pattern - exact path match or glob
		matched, _ := filepath.Match(pattern, filePath)
		return matched || strings.HasPrefix(filePath, pattern+"/")

	case strings.HasPrefix(pattern, "*."):
		// Extension pattern - match file extension
		return strings.HasSuffix(filePath, pattern[1:])

	case strings.Contains(pattern, "*"):
		// Glob pattern - use filepath.Match
		// Check against filename only
		filename := filepath.Base(filePath)
		matched, _ := filepath.Match(pattern, filename)
		if matched {
			return true
		}
		// Also check against full path
		matched, _ = filepath.Match(pattern, filePath)
		return matched

	default:
		// Exact filename match - check if any part of the path matches
		parts := strings.Split(filePath, "/")
		for _, part := range parts {
			if part == pattern {
				return true
			}
		}
		// Also check if the pattern matches the full path
		return filePath == pattern
	}
}

// GetPatterns returns the loaded ignore patterns
func (p *Parser) GetPatterns() []string {
	return p.patterns
}

// HasPatterns returns true if any patterns are loaded
func (p *Parser) HasPatterns() bool {
	return len(p.patterns) > 0
}
