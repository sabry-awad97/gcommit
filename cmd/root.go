package cmd

import (
	"fmt"
	"os"
	"strings"

	"gcommit/internal/ai"
	"gcommit/internal/banner"
	"gcommit/internal/config"
	"gcommit/internal/git"
	"gcommit/internal/prompt"
	"gcommit/internal/ui"

	"github.com/spf13/cobra"
)

var (
	apiKey      string
	dryRun      bool
	interactive bool
	verbose     bool
	push        bool
)

var rootCmd = &cobra.Command{
	Use:   "gcommit",
	Short: "🤖 AI-powered, beautiful Git commit assistant",
	Long: `gcommit is an AI-powered Git commit assistant that generates beautiful, 
conventional commit messages based on your staged changes.

Features:
• 🤖 AI-powered commit message generation using Google Gemini
• 🎨 Beautiful terminal UI with interactive prompts
• 📝 Follows conventional commit standards
• 🔍 Analyzes git diff to understand changes
• ✨ Interactive mode for reviewing and editing messages`,
	RunE: runGcommit,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.Flags().StringVarP(&apiKey, "api-key", "k", "", "Google Gemini API key (or set GEMINI_API_KEY env var)")
	rootCmd.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "Generate commit message without committing")
	rootCmd.Flags().BoolVarP(&interactive, "interactive", "i", true, "Interactive mode for reviewing messages")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	rootCmd.Flags().BoolVarP(&push, "push", "p", false, "Push to remote origin after committing")
}

func runGcommit(cmd *cobra.Command, args []string) error {
	// Display banner
	if !verbose {
		banner.DisplayCompactBanner()
	} else {
		banner.DisplayMainBanner()
	}

	// Get API key from multiple sources (priority: flag > env var > config file)
	if apiKey == "" {
		apiKey = os.Getenv("GEMINI_API_KEY")
	}
	if apiKey == "" {
		// Try to get from config file
		configManager := config.New()
		configAPIKey, err := configManager.GetAPIKey()
		if err != nil {
			return fmt.Errorf("failed to read config: %w", err)
		}
		apiKey = configAPIKey
	}
	if apiKey == "" {
		return fmt.Errorf("API key required: use --api-key flag, set GEMINI_API_KEY environment variable, or run 'gcommit config set api-key your-key'")
	}

	// Initialize components
	gitClient := git.New()
	aiClient := ai.NewGemini(apiKey)
	prompter := prompt.New()
	uiClient := ui.New(verbose)

	// Check if we're in a git repository
	if !gitClient.IsGitRepo() {
		return fmt.Errorf("not a git repository")
	}

	// Check for staged changes first
	hasStagedChanges, err := gitClient.HasStagedChanges()
	if err != nil {
		return fmt.Errorf("failed to check staged changes: %w", err)
	}

	// If no staged changes, check for unstaged changes and offer to stage them
	if !hasStagedChanges {
		hasUnstagedChanges, err := gitClient.HasUnstagedChanges()
		if err != nil {
			return fmt.Errorf("failed to check unstaged changes: %w", err)
		}

		if !hasUnstagedChanges {
			uiClient.ShowWarning("No changes found. Make some changes first, then run gcommit.")
			return nil
		}

		// Get unstaged files
		unstagedFiles, err := gitClient.GetUnstagedFiles()
		if err != nil {
			return fmt.Errorf("failed to get unstaged files: %w", err)
		}

		// Show file selection UI with FileStatus objects
		selectedFiles, shouldStage, err := uiClient.ShowFileSelection(unstagedFiles)
		if err != nil {
			return fmt.Errorf("failed to show file selection: %w", err)
		}

		if !shouldStage {
			uiClient.ShowInfo("No files staged. Exiting.")
			return nil
		}

		// Stage the selected files
		if err := gitClient.StageFiles(selectedFiles); err != nil {
			return fmt.Errorf("failed to stage files: %w", err)
		}

		totalFiles := len(unstagedFiles)
		allSelected := len(selectedFiles) == totalFiles
		uiClient.ShowStagingSummary(selectedFiles, allSelected)
	}

	// Get git diff
	diff, err := gitClient.GetStagedDiff()
	if err != nil {
		return fmt.Errorf("failed to get git diff: %w", err)
	}

	if verbose {
		uiClient.ShowVerboseInfo(fmt.Sprintf("Analyzing %d lines of changes...", len(diff)))
	}

	// Check git user configuration before proceeding
	userSignature, err := gitClient.GetUserSignature()
	if err != nil {
		uiClient.ShowWarning(fmt.Sprintf("Could not get git user info: %v. Using default signature.", err))
		userSignature = ""

		// Check if this will cause commit to fail
		if !dryRun {
			uiClient.ShowError("❌ Git user configuration is required for committing.")
			uiClient.ShowInfo("")
			uiClient.ShowInfo("🔧 Quick Fix - Run these commands to configure your git identity:")
			uiClient.ShowInfo("  git config --global user.name \"Your Name\"")
			uiClient.ShowInfo("  git config --global user.email \"your.email@example.com\"")
			uiClient.ShowInfo("")
			uiClient.ShowInfo("💡 Alternative options:")
			uiClient.ShowInfo("  • Use --dry-run to preview commit messages without committing")
			uiClient.ShowInfo("  • Set identity for this repository only (remove --global)")
			uiClient.ShowInfo("")
			uiClient.ShowInfo("📚 Learn more: https://git-scm.com/book/en/v2/Getting-Started-First-Time-Git-Setup")
			return nil
		}
	}

	// Generate commit message using AI with user signature
	uiClient.ShowSpinner("Generating commit message with AI...")
	commitMsg, err := aiClient.GenerateCommitMessage(prompter.BuildPromptWithUserSignature(diff, prompt.GitmojiStyle, "English", userSignature))
	if err != nil {
		return fmt.Errorf("failed to generate commit message: %w", err)
	}

	// Show generated message
	uiClient.ShowSuccess("Generated commit message:")
	uiClient.ShowCommitMessage(commitMsg)

	if verbose {
		uiClient.ShowVerboseInfo(fmt.Sprintf("Full message: %s", commitMsg))
	}

	if dryRun {
		uiClient.ShowInfo("Dry run mode - not committing changes")
		return nil
	}

	// Interactive mode - let user review/edit with regeneration loop
	if interactive {
		for {
			finalMsg, action, shouldCommit, err := uiClient.ReviewCommitMessage(commitMsg)
			if err != nil {
				return fmt.Errorf("failed to review commit message: %w", err)
			}

			if action == "regenerate" {
				// Regenerate the commit message with previous message context
				uiClient.ShowSpinner("Regenerating commit message with AI...")
				newCommitMsg, err := aiClient.GenerateCommitMessage(prompter.BuildPromptWithUserSignatureAndPrevious(diff, prompt.GitmojiStyle, "English", userSignature, commitMsg))
				if err != nil {
					uiClient.HideSpinner()
					uiClient.ShowError(fmt.Sprintf("❌ Failed to regenerate: %v", err))
					uiClient.ShowInfo("💡 Using previous message instead")
					break
				}
				uiClient.HideSpinner()
				uiClient.ShowSuccess("🔄 Regenerated commit message:")
				uiClient.ShowCommitMessage(newCommitMsg)
				commitMsg = newCommitMsg
				continue // Loop back to review the new message
			}

			if !shouldCommit {
				uiClient.ShowInfo("Commit cancelled")
				return nil
			}

			commitMsg = finalMsg
			break // Exit the loop when user chooses to commit or edit
		}
	}

	// Commit the changes
	if err := gitClient.Commit(commitMsg); err != nil {
		// Handle git commit errors gracefully
		if strings.Contains(err.Error(), "git user identity not configured") {
			uiClient.ShowError("Git user identity not configured.")
			uiClient.ShowInfo("")
			uiClient.ShowInfo("🔧 Quick Fix - Run these commands to set your identity:")
			uiClient.ShowInfo("  git config --global user.name \"Your Name\"")
			uiClient.ShowInfo("  git config --global user.email \"your.email@example.com\"")
			uiClient.ShowInfo("")
			uiClient.ShowInfo("💡 Then try running gcommit again, or use --dry-run to preview messages.")
			uiClient.ShowInfo("📚 Learn more: https://git-scm.com/book/en/v2/Getting-Started-First-Time-Git-Setup")
			return nil // Don't return error, just inform user
		}
		if strings.Contains(err.Error(), "git lock file conflict") {
			uiClient.ShowError("Git lock file conflict detected.")
			uiClient.ShowInfo("")
			uiClient.ShowInfo("🔧 Quick Fix - Try one of these solutions:")
			uiClient.ShowInfo("  1. Wait for other git processes to finish")
			uiClient.ShowInfo("  2. Close any git-related editors or IDEs")
			uiClient.ShowInfo("  3. Remove lock file manually: rm .git/HEAD.lock")
			uiClient.ShowInfo("")
			uiClient.ShowInfo("💡 Then try running gcommit again.")
			return nil // Don't return error, just inform user
		}
		return fmt.Errorf("failed to commit: %w", err)
	}

	uiClient.ShowSuccess("✨ Successfully committed changes!")

	// Push to remote origin if requested
	if push {
		uiClient.ShowSpinner("Pushing to remote origin...")
		if err := gitClient.Push(); err != nil {
			uiClient.HideSpinner()
			if strings.Contains(err.Error(), "no remote origin configured") {
				uiClient.ShowWarning("⚠️  No remote origin configured - skipping push")
				uiClient.ShowInfo("To add a remote origin, run: git remote add origin <repository-url>")
			} else {
				uiClient.ShowError(fmt.Sprintf("❌ Failed to push: %v", err))
				uiClient.ShowInfo("💡 You can manually push later with: git push")
			}
		} else {
			uiClient.HideSpinner()
			uiClient.ShowSuccess("🚀 Successfully pushed to remote origin!")
		}
	}

	return nil
}
