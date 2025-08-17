package git

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	ignore "github.com/sabhiram/go-gitignore"
)

// Client handles Git operations
type Client struct{}

// CleanupLockFiles removes stale Git lock files that might cause conflicts
func (c *Client) CleanupLockFiles() error {
	repoInfo, err := c.GetRepoInfo()
	if err != nil {
		return err
	}

	gitDir := filepath.Join(repoInfo.Root, ".git")

	// List of common lock files that can be safely removed if stale
	lockFiles := []string{
		"HEAD.lock",
		"index.lock",
		"AUTO_MERGE.lock",
		"MERGE_HEAD.lock",
		"CHERRY_PICK_HEAD.lock",
		"REVERT_HEAD.lock",
	}

	for _, lockFile := range lockFiles {
		lockPath := filepath.Join(gitDir, lockFile)
		if _, err := os.Stat(lockPath); err == nil {
			// Check if the lock file is stale (older than 5 minutes)
			if info, err := os.Stat(lockPath); err == nil {
				if time.Since(info.ModTime()) > 5*time.Minute {
					if err := os.Remove(lockPath); err == nil {
						// Lock file was successfully removed
					}
				}
			}
		}
	}

	return nil
}

// New creates a new Git client
func New() *Client {
	return &Client{}
}

// IsGitRepo checks if the current directory is a Git repository
func (c *Client) IsGitRepo() bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	err := cmd.Run()
	return err == nil
}

// HasStagedChanges checks if there are any staged changes
func (c *Client) HasStagedChanges() (bool, error) {
	cmd := exec.Command("git", "diff", "--cached", "--name-only")
	output, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("failed to check staged changes: %w", err)
	}

	return len(strings.TrimSpace(string(output))) > 0, nil
}

// GetStagedDiff returns the staged diff as a slice of strings
func (c *Client) GetStagedDiff() ([]string, error) {
	cmd := exec.Command("git", "diff", "--cached", "--no-color")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get staged diff: %w", err)
	}

	var lines []string
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan diff output: %w", err)
	}

	return lines, nil
}

// GetRepoInfo returns basic repository information
func (c *Client) GetRepoInfo() (*RepoInfo, error) {
	info := &RepoInfo{}

	// Get repository root
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get repo root: %w", err)
	}
	info.Root = strings.TrimSpace(string(output))

	// Get current branch
	cmd = exec.Command("git", "branch", "--show-current")
	output, err = cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get current branch: %w", err)
	}
	info.Branch = strings.TrimSpace(string(output))

	// Get repository name from remote origin or directory name
	cmd = exec.Command("git", "remote", "get-url", "origin")
	output, err = cmd.Output()
	if err == nil {
		remoteURL := strings.TrimSpace(string(output))
		info.Name = extractRepoNameFromURL(remoteURL)
	} else {
		// Fallback to directory name
		info.Name = filepath.Base(info.Root)
	}

	return info, nil
}

// GetStagedFiles returns a list of staged files with their status, filtered by .gcommitignore
func (c *Client) GetStagedFiles() ([]FileStatus, error) {
	cmd := exec.Command("git", "diff", "--cached", "--name-status")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get staged files: %w", err)
	}

	// Load .gcommitignore patterns
	repoInfo, err := c.GetRepoInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to get repo info: %w", err)
	}

	// Load gitignore patterns from .gcommitignore file
	ignorePath := filepath.Join(repoInfo.Root, ".gcommitignore")
	var ignoreParser *ignore.GitIgnore
	if _, err := os.Stat(ignorePath); err == nil {
		ignoreParser, err = ignore.CompileIgnoreFile(ignorePath)
		if err != nil {
			return nil, fmt.Errorf("failed to load .gcommitignore: %w", err)
		}
	}

	var files []FileStatus
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) >= 2 {
			path := strings.Join(parts[1:], " ")

			// Check if file should be ignored
			shouldIgnore := false
			if ignoreParser != nil {
				shouldIgnore = ignoreParser.MatchesPath(path)
			}

			if !shouldIgnore {
				status := FileStatus{
					Status: parts[0],
					Path:   path,
				}
				files = append(files, status)
			}
		}
	}

	return files, nil
}

// Commit creates a commit with the given message
func (c *Client) Commit(message string) error {
	cmd := exec.Command("git", "commit", "-m", message)
	output, err := cmd.CombinedOutput()
	outputStr := string(output)

	if err != nil {
		// Check for common git commit errors and provide helpful messages
		if strings.Contains(outputStr, "Author identity unknown") ||
			strings.Contains(outputStr, "Please tell me who you are") ||
			strings.Contains(outputStr, "unable to auto-detect email address") {
			return fmt.Errorf("git user identity not configured. Run:\n  git config --global user.name \"Your Name\"\n  git config --global user.email \"you@example.com\"")
		}
		if strings.Contains(outputStr, "nothing to commit") {
			return fmt.Errorf("no changes to commit")
		}
		if strings.Contains(outputStr, "cannot lock ref") || strings.Contains(outputStr, "HEAD.lock") {
			return fmt.Errorf("git lock file conflict. Another git process may be running or crashed.\nTo fix: rm .git/HEAD.lock\nOr wait for other git processes to finish")
		}
		return fmt.Errorf("git commit failed: %s", outputStr)
	}

	// Check if commit was successful but there are warnings about lock files
	if strings.Contains(outputStr, "cannot lock ref") || strings.Contains(outputStr, "HEAD.lock") {
		return fmt.Errorf("git lock file conflict. Another git process may be running or crashed.\nTo fix: rm .git/HEAD.lock\nOr wait for other git processes to finish")
	}

	return nil
}

// Push pushes the current branch to remote origin
func (c *Client) Push() error {
	// First check if we have a remote origin
	cmd := exec.Command("git", "remote", "get-url", "origin")
	_, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("no remote origin configured")
	}

	// Get current branch
	branch, err := c.GetCurrentBranch()
	if err != nil {
		return fmt.Errorf("failed to get current branch: %w", err)
	}

	// Push to origin
	cmd = exec.Command("git", "push", "origin", branch)
	output, err := cmd.CombinedOutput()
	if err != nil {
		outputStr := string(output)
		if strings.Contains(outputStr, "no upstream branch") {
			// Set upstream and push
			cmd = exec.Command("git", "push", "--set-upstream", "origin", branch)
			output, err = cmd.CombinedOutput()
			if err != nil {
				return fmt.Errorf("failed to push with upstream: %s", string(output))
			}
		} else {
			return fmt.Errorf("git push failed: %s", outputStr)
		}
	}
	return nil
}

// GetUnstagedFiles returns a list of unstaged files with their status, filtered by .gcommitignore
func (c *Client) GetUnstagedFiles() ([]FileStatus, error) {
	cmd := exec.Command("git", "status", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get unstaged files: %w", err)
	}

	// Load .gcommitignore patterns
	repoInfo, err := c.GetRepoInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to get repo info: %w", err)
	}

	// Load gitignore patterns from .gcommitignore file
	ignorePath := filepath.Join(repoInfo.Root, ".gcommitignore")
	var ignoreParser *ignore.GitIgnore
	if _, err := os.Stat(ignorePath); err == nil {
		ignoreParser, err = ignore.CompileIgnoreFile(ignorePath)
		if err != nil {
			return nil, fmt.Errorf("failed to load .gcommitignore: %w", err)
		}
	}

	var files []FileStatus
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := scanner.Text() // Don't trim - we need to preserve the exact format
		if line == "" {
			continue
		}

		if len(line) >= 3 {
			status := string(line[0:2])
			path := strings.TrimSpace(line[3:])

			// Include files that have unstaged changes
			// For git status --porcelain:
			// - First character: staged changes
			// - Second character: unstaged changes
			// We want files with unstaged changes (second character is not ' ' or '.')
			// OR files that are untracked (status starts with '??')
			if line[1] != ' ' && line[1] != '.' || strings.HasPrefix(status, "??") {
				// Check if file should be ignored
				shouldIgnore := false
				if ignoreParser != nil {
					shouldIgnore = ignoreParser.MatchesPath(path)
				}

				if !shouldIgnore {
					files = append(files, FileStatus{
						Status: status,
						Path:   path,
					})
				}
			}
		}
	}

	return files, nil
}

// HasUnstagedChanges checks if there are any unstaged changes
func (c *Client) HasUnstagedChanges() (bool, error) {
	files, err := c.GetUnstagedFiles()
	if err != nil {
		return false, err
	}
	return len(files) > 0, nil
}

// StageFiles stages the specified files
func (c *Client) StageFiles(files []string) error {
	if len(files) == 0 {
		return nil
	}

	args := append([]string{"add"}, files...)
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to stage files: %w", err)
	}

	return nil
}

// StageAllFiles stages all unstaged files
func (c *Client) StageAllFiles() error {
	cmd := exec.Command("git", "add", ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to stage all files: %w", err)
	}

	return nil
}

// GetLastCommitMessage returns the last commit message
func (c *Client) GetLastCommitMessage() (string, error) {
	cmd := exec.Command("git", "log", "-1", "--pretty=format:%s")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get last commit message: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}

// GetCurrentBranch returns the current git branch
func (c *Client) GetCurrentBranch() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// GetUserName returns the git user.name configuration
func (c *Client) GetUserName() (string, error) {
	cmd := exec.Command("git", "config", "user.name")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get git user.name: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// GetUserEmail returns the git user.email configuration
func (c *Client) GetUserEmail() (string, error) {
	cmd := exec.Command("git", "config", "user.email")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get git user.email: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// GetUserSignature returns the git user signature for Signed-off-by footer
func (c *Client) GetUserSignature() (string, error) {
	name, err := c.GetUserName()
	if err != nil {
		return "", err
	}

	email, err := c.GetUserEmail()
	if err != nil {
		return "", err
	}

	if name == "" || email == "" {
		return "", fmt.Errorf("git user.name and user.email must be configured")
	}

	return fmt.Sprintf("%s <%s>", name, email), nil
}

// RepoInfo contains basic repository information
type RepoInfo struct {
	Root   string
	Branch string
	Name   string
}

// FileStatus represents a file with its git status
type FileStatus struct {
	Status string
	Path   string
}

// BranchSuggestion represents a suggested branch name with metadata
type BranchSuggestion struct {
	Name        string
	Type        string // feature, bugfix, hotfix, docs, etc.
	Description string
	Confidence  int // 1-10 confidence score
}

// BranchConfig holds configuration for branch suggestions
type BranchConfig struct {
	MainBranches      []string          // main, master, develop, etc.
	PrefixMappings    map[string]string // commit type -> branch prefix
	EnableSuggestions bool
	CustomPrefixes    []string
}

// MergeInfo contains information about a potential merge
type MergeInfo struct {
	SourceBranch   string
	TargetBranch   string
	CommitsAhead   int
	CommitsBehind  int
	FilesChanged   []string
	CanFastForward bool
	HasConflicts   bool
	ConflictFiles  []string
}

// MergeStrategy represents different merge strategies
type MergeStrategy string

const (
	MergeStrategyFastForward MergeStrategy = "fast-forward"
	MergeStrategyMergeCommit MergeStrategy = "merge-commit"
	MergeStrategySquash      MergeStrategy = "squash"
	MergeStrategyRebase      MergeStrategy = "rebase"
)

// MergeOption represents a merge option with metadata
type MergeOption struct {
	Strategy    MergeStrategy
	Name        string
	Description string
	Available   bool
	Recommended bool
}

// GetStatusDisplay returns the display text and color for a git status
func (fs FileStatus) GetStatusDisplay() (string, string) {
	switch fs.Status {
	// Staged changes (first character)
	case "A ":
		return "new file:", "green"
	case "M ":
		return "modified:", "yellow"
	case "D ":
		return "deleted:", "red"
	case "R ":
		return "renamed:", "blue"
	case "C ":
		return "copied:", "blue"
	case "T ":
		return "type changed:", "magenta"

	// Unstaged changes (second character)
	case " A":
		return "new file:", "green"
	case " M":
		return "modified:", "yellow"
	case " D":
		return "deleted:", "red"
	case " R":
		return "renamed:", "blue"
	case " C":
		return "copied:", "blue"
	case " T":
		return "type changed:", "magenta"

	// Both staged and unstaged
	case "MM":
		return "modified:", "yellow"
	case "AA":
		return "new file:", "green"
	case "DD":
		return "deleted:", "red"

	// Special cases
	case "??":
		return "untracked:", "cyan"
	case "!!":
		return "ignored:", "white"
	case "UU":
		return "unmerged:", "red"

	default:
		return "unknown:", "white"
	}
}

// extractRepoNameFromURL extracts repository name from Git URL
func extractRepoNameFromURL(url string) string {
	// Handle SSH URLs like git@github.com:user/repo.git
	if strings.Contains(url, ":") && !strings.HasPrefix(url, "http") {
		parts := strings.Split(url, ":")
		if len(parts) > 1 {
			path := parts[len(parts)-1]
			return strings.TrimSuffix(filepath.Base(path), ".git")
		}
	}

	// Handle HTTPS URLs
	if strings.HasPrefix(url, "http") {
		path := strings.TrimSuffix(url, ".git")
		return filepath.Base(path)
	}

	// Fallback
	return filepath.Base(strings.TrimSuffix(url, ".git"))
}

// IsOnMainBranch checks if the current branch is a main branch
func (c *Client) IsOnMainBranch(config BranchConfig) (bool, string, error) {
	currentBranch, err := c.GetCurrentBranch()
	if err != nil {
		return false, "", err
	}

	if slices.Contains(config.MainBranches, currentBranch) {
		return true, currentBranch, nil
	}

	return false, currentBranch, nil
}

// GetDefaultBranchConfig returns default configuration for branch suggestions
func GetDefaultBranchConfig() BranchConfig {
	return BranchConfig{
		MainBranches: []string{"main", "master", "develop", "dev"},
		PrefixMappings: map[string]string{
			"feat":     "feature",
			"feature":  "feature",
			"fix":      "bugfix",
			"bugfix":   "bugfix",
			"hotfix":   "hotfix",
			"docs":     "docs",
			"doc":      "docs",
			"style":    "style",
			"refactor": "refactor",
			"test":     "test",
			"chore":    "chore",
			"ci":       "ci",
			"build":    "build",
		},
		EnableSuggestions: true,
		CustomPrefixes:    []string{},
	}
}

// CreateBranch creates a new git branch and switches to it
func (c *Client) CreateBranch(branchName string) error {
	// Create the branch
	cmd := exec.Command("git", "checkout", "-b", branchName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create branch %s: %w", branchName, err)
	}

	return nil
}

// PushBranch pushes the current branch to origin
func (c *Client) PushBranch(branchName string, setUpstream bool) error {
	var args []string
	if setUpstream {
		args = []string{"push", "-u", "origin", branchName}
	} else {
		args = []string{"push", "origin", branchName}
	}

	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to push branch %s: %w", branchName, err)
	}

	return nil
}

// GetMergeInfo analyzes the current branch for merge readiness
func (c *Client) GetMergeInfo(targetBranch string) (*MergeInfo, error) {
	currentBranch, err := c.GetCurrentBranch()
	if err != nil {
		return nil, fmt.Errorf("failed to get current branch: %w", err)
	}

	if currentBranch == targetBranch {
		return nil, fmt.Errorf("cannot merge branch into itself")
	}

	// Get commits ahead/behind
	commitsAhead, commitsBehind, err := c.getCommitComparison(currentBranch, targetBranch)
	if err != nil {
		return nil, fmt.Errorf("failed to get commit comparison: %w", err)
	}

	// Get changed files
	changedFiles, err := c.getChangedFilesBetweenBranches(currentBranch, targetBranch)
	if err != nil {
		return nil, fmt.Errorf("failed to get changed files: %w", err)
	}

	// Check if fast-forward is possible
	canFastForward, err := c.canFastForward(currentBranch, targetBranch)
	if err != nil {
		return nil, fmt.Errorf("failed to check fast-forward possibility: %w", err)
	}

	// Check for merge conflicts
	hasConflicts, conflictFiles, err := c.checkMergeConflicts(currentBranch, targetBranch)
	if err != nil {
		return nil, fmt.Errorf("failed to check merge conflicts: %w", err)
	}

	return &MergeInfo{
		SourceBranch:   currentBranch,
		TargetBranch:   targetBranch,
		CommitsAhead:   commitsAhead,
		CommitsBehind:  commitsBehind,
		FilesChanged:   changedFiles,
		CanFastForward: canFastForward,
		HasConflicts:   hasConflicts,
		ConflictFiles:  conflictFiles,
	}, nil
}

// getCommitComparison returns commits ahead and behind between branches
func (c *Client) getCommitComparison(sourceBranch, targetBranch string) (int, int, error) {
	// Get commits ahead (source has commits that target doesn't)
	cmd := exec.Command("git", "rev-list", "--count", targetBranch+".."+sourceBranch)
	output, err := cmd.Output()
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get commits ahead: %w", err)
	}
	commitsAhead := 0
	if len(strings.TrimSpace(string(output))) > 0 {
		fmt.Sscanf(strings.TrimSpace(string(output)), "%d", &commitsAhead)
	}

	// Get commits behind (target has commits that source doesn't)
	cmd = exec.Command("git", "rev-list", "--count", sourceBranch+".."+targetBranch)
	output, err = cmd.Output()
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get commits behind: %w", err)
	}
	commitsBehind := 0
	if len(strings.TrimSpace(string(output))) > 0 {
		fmt.Sscanf(strings.TrimSpace(string(output)), "%d", &commitsBehind)
	}

	return commitsAhead, commitsBehind, nil
}

// getChangedFilesBetweenBranches returns files changed between branches
func (c *Client) getChangedFilesBetweenBranches(sourceBranch, targetBranch string) ([]string, error) {
	cmd := exec.Command("git", "diff", "--name-only", targetBranch+".."+sourceBranch)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get changed files: %w", err)
	}

	files := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(files) == 1 && files[0] == "" {
		return []string{}, nil
	}

	return files, nil
}

// canFastForward checks if a fast-forward merge is possible
func (c *Client) canFastForward(sourceBranch, targetBranch string) (bool, error) {
	// Fast-forward is possible if target branch is an ancestor of source branch
	// and source branch has no commits that target doesn't have
	cmd := exec.Command("git", "merge-base", "--is-ancestor", targetBranch, sourceBranch)
	err := cmd.Run()
	if err != nil {
		return false, nil // Not an ancestor, so no fast-forward
	}

	// Check if target has any commits that source doesn't have
	_, commitsBehind, err := c.getCommitComparison(sourceBranch, targetBranch)
	if err != nil {
		return false, err
	}

	return commitsBehind == 0, nil
}

// checkMergeConflicts checks for potential merge conflicts
func (c *Client) checkMergeConflicts(sourceBranch, targetBranch string) (bool, []string, error) {
	// First, get the merge base
	mergeBaseCmd := exec.Command("git", "merge-base", sourceBranch, targetBranch)
	mergeBaseOutput, err := mergeBaseCmd.Output()
	if err != nil {
		// If merge-base fails, assume no conflicts for now
		return false, []string{}, nil
	}
	mergeBase := strings.TrimSpace(string(mergeBaseOutput))

	// Create a temporary merge to check for conflicts using the merge base
	cmd := exec.Command("git", "merge-tree", mergeBase, sourceBranch, targetBranch)

	output, err := cmd.Output()
	if err != nil {
		// If merge-tree fails, assume no conflicts for now
		return false, []string{}, nil
	}

	outputStr := string(output)
	if strings.Contains(outputStr, "<<<<<<< ") {
		// Parse conflict files from output
		lines := strings.Split(outputStr, "\n")
		var conflictFiles []string
		for _, line := range lines {
			if strings.HasPrefix(line, "changed in both") {
				parts := strings.Fields(line)
				if len(parts) > 3 {
					conflictFiles = append(conflictFiles, parts[len(parts)-1])
				}
			}
		}
		return true, conflictFiles, nil
	}

	return false, []string{}, nil
}

// GetMergeOptions returns available merge strategies for the current situation
func (c *Client) GetMergeOptions(mergeInfo *MergeInfo) []MergeOption {
	options := []MergeOption{
		{
			Strategy:    MergeStrategyFastForward,
			Name:        "🚀 Fast-forward merge",
			Description: "Clean linear history - moves target branch pointer forward",
			Available:   mergeInfo.CanFastForward && !mergeInfo.HasConflicts,
			Recommended: mergeInfo.CanFastForward && !mergeInfo.HasConflicts,
		},
		{
			Strategy:    MergeStrategyMergeCommit,
			Name:        "🔀 Merge commit",
			Description: "Preserves branch context with explicit merge commit",
			Available:   !mergeInfo.HasConflicts,
			Recommended: !mergeInfo.CanFastForward && !mergeInfo.HasConflicts,
		},
		{
			Strategy:    MergeStrategySquash,
			Name:        "📦 Squash merge",
			Description: "Combines all commits into single commit on target branch",
			Available:   !mergeInfo.HasConflicts,
			Recommended: false,
		},
		{
			Strategy:    MergeStrategyRebase,
			Name:        "📈 Rebase and merge",
			Description: "Replays commits on top of target branch for linear history",
			Available:   !mergeInfo.HasConflicts && mergeInfo.CommitsBehind == 0,
			Recommended: false,
		},
	}

	return options
}

// ExecuteMerge performs the actual merge operation
func (c *Client) ExecuteMerge(strategy MergeStrategy, sourceBranch, targetBranch, mergeMessage string) error {
	// Switch to target branch first
	if err := c.SwitchBranch(targetBranch); err != nil {
		return fmt.Errorf("failed to switch to target branch: %w", err)
	}

	var cmd *exec.Cmd
	switch strategy {
	case MergeStrategyFastForward:
		cmd = exec.Command("git", "merge", "--ff-only", sourceBranch)
	case MergeStrategyMergeCommit:
		if mergeMessage != "" {
			cmd = exec.Command("git", "merge", "--no-ff", "-m", mergeMessage, sourceBranch)
		} else {
			cmd = exec.Command("git", "merge", "--no-ff", sourceBranch)
		}
	case MergeStrategySquash:
		cmd = exec.Command("git", "merge", "--squash", sourceBranch)
	case MergeStrategyRebase:
		// First rebase, then merge
		rebaseCmd := exec.Command("git", "rebase", targetBranch, sourceBranch)
		if err := rebaseCmd.Run(); err != nil {
			return fmt.Errorf("failed to rebase: %w", err)
		}
		cmd = exec.Command("git", "merge", "--ff-only", sourceBranch)
	default:
		return fmt.Errorf("unsupported merge strategy: %s", strategy)
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("merge failed: %w", err)
	}

	// For squash merge, we need to commit manually
	if strategy == MergeStrategySquash {
		commitCmd := exec.Command("git", "commit")
		if mergeMessage != "" {
			commitCmd = exec.Command("git", "commit", "-m", mergeMessage)
		}
		commitCmd.Stdout = os.Stdout
		commitCmd.Stderr = os.Stderr

		if err := commitCmd.Run(); err != nil {
			return fmt.Errorf("failed to commit squash merge: %w", err)
		}
	}

	return nil
}

// BranchExists checks if a branch exists without switching to it
func (c *Client) BranchExists(branchName string) bool {
	cmd := exec.Command("git", "show-ref", "--verify", "--quiet", fmt.Sprintf("refs/heads/%s", branchName))
	err := cmd.Run()
	return err == nil
}

// SwitchBranch switches to the specified branch
func (c *Client) SwitchBranch(branchName string) error {
	cmd := exec.Command("git", "checkout", branchName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to switch to branch %s: %w", branchName, err)
	}
	return nil
}

// DeleteBranch deletes a local branch
func (c *Client) DeleteBranch(branchName string, force bool) error {
	var cmd *exec.Cmd
	if force {
		cmd = exec.Command("git", "branch", "-D", branchName)
	} else {
		cmd = exec.Command("git", "branch", "-d", branchName)
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to delete branch %s: %w", branchName, err)
	}
	return nil
}

// DeleteRemoteBranch deletes a remote branch
func (c *Client) DeleteRemoteBranch(branchName string) error {
	cmd := exec.Command("git", "push", "origin", "--delete", branchName)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to delete remote branch %s: %w", branchName, err)
	}
	return nil
}

// CreateTag creates a git tag
func (c *Client) CreateTag(tagName, message string) error {
	var cmd *exec.Cmd
	if message != "" {
		cmd = exec.Command("git", "tag", "-a", tagName, "-m", message)
	} else {
		cmd = exec.Command("git", "tag", tagName)
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create tag %s: %w", tagName, err)
	}
	return nil
}
