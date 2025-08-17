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

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

var (
	apiKey      string
	aiProvider  string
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
• 🤖 AI-powered commit message generation using Google Gemini or Ollama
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
	rootCmd.Flags().StringVarP(&aiProvider, "ai-provider", "", "", "AI provider to use (gemini or ollama)")
	rootCmd.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "Generate commit message without committing")
	rootCmd.Flags().BoolVarP(&interactive, "interactive", "i", true, "Interactive mode for reviewing messages")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	rootCmd.Flags().BoolVarP(&push, "push", "p", false, "Push to remote origin after committing")
}

func runGcommit(cmd *cobra.Command, args []string) error {
	// Display banner
	if verbose {
		banner.DisplayCompactBanner() // Compact banner in verbose mode to save space
	} else {
		banner.DisplayMainBanner() // Beautiful main banner by default
	}

	// Initialize configuration manager and UI client
	configManager := config.New()
	uiClient := ui.New(verbose)

	// Determine AI provider (priority: flag > interactive selection)
	provider := aiProvider
	if provider == "" {
		// Show interactive provider selection
		selectedProvider, err := showProviderSelection(configManager, uiClient)
		if err != nil {
			return fmt.Errorf("failed to select AI provider: %w", err)
		}
		provider = selectedProvider
	}

	// Initialize AI client based on provider
	var aiClient ai.Provider
	var err error

	switch provider {
	case "gemini":
		// Get Gemini API key from multiple sources (priority: flag > env var > config file)
		geminiKey := apiKey
		if geminiKey == "" {
			geminiKey = os.Getenv("GEMINI_API_KEY")
		}
		if geminiKey == "" {
			geminiKey, err = configManager.GetGeminiAPIKey()
			if err != nil {
				return fmt.Errorf("failed to read Gemini API key from config: %w", err)
			}
		}
		if geminiKey == "" {
			return fmt.Errorf("gemini API key required: use --api-key flag, set GEMINI_API_KEY environment variable, or run 'gcommit config set gemini-api-key your-key'")
		}
		aiClient = ai.NewGemini(geminiKey)

	case "ollama":
		// Get Ollama configuration
		ollamaURL, err := configManager.GetOllamaURL()
		if err != nil {
			return fmt.Errorf("failed to read Ollama config: %w", err)
		}

		ollamaClient := ai.NewOllama(ollamaURL, "")

		// Check if Ollama is available
		if err := ollamaClient.IsAvailable(); err != nil {
			return fmt.Errorf("ollama is not available: %w\n\nMake sure Ollama is running:\n  ollama serve\n\nOr configure a different provider:\n  gcommit config set ai-provider gemini", err)
		}

		// Get available models and let user select
		models, err := ollamaClient.ListModels()
		if err != nil {
			return fmt.Errorf("failed to get Ollama models: %w", err)
		}

		if len(models) == 0 {
			return fmt.Errorf("no Ollama models available. Pull a model first:\n  ollama pull llama3.2")
		}

		// Show model selection UI
		selectedModel, err := uiClient.ShowModelSelection(models)
		if err != nil {
			return fmt.Errorf("failed to show model selection: %w", err)
		}

		if selectedModel == "" {
			return fmt.Errorf("no model selected")
		}

		// Set the selected model
		ollamaClient.SetModel(selectedModel)

		if verbose {
			uiClient.ShowVerboseInfo(fmt.Sprintf("Using Ollama model: %s", selectedModel))
		}

		aiClient = ollamaClient

	default:
		return fmt.Errorf("unsupported AI provider: %s (supported: gemini, ollama)", provider)
	}

	// Initialize other components
	gitClient := git.New()
	prompter := prompt.New()

	// Check if we're in a git repository
	if !gitClient.IsGitRepo() {
		return fmt.Errorf("not a git repository")
	}

	// Check if we're on a main branch and offer to create a feature branch
	branchConfig := git.GetDefaultBranchConfig()
	isOnMain, currentBranch, err := gitClient.IsOnMainBranch(branchConfig)
	var shouldCreateBranch bool
	if err != nil {
		if verbose {
			uiClient.ShowVerboseInfo(fmt.Sprintf("Could not determine current branch: %v", err))
		}
	} else if isOnMain && branchConfig.EnableSuggestions {
		// Show warning and offer to create branch
		action, err := uiClient.ShowMainBranchWarning(currentBranch)
		if err != nil {
			return fmt.Errorf("failed to show main branch warning: %w", err)
		}

		switch action {
		case "cancel":
			return fmt.Errorf("operation cancelled")
		case "create_branch":
			shouldCreateBranch = true
		case "continue":
			// Continue with normal flow
		}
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

	// Branch creation logic will use the shouldCreateBranch variable set earlier

	// Create branch if requested
	if shouldCreateBranch {
		// Get changed files for AI analysis
		changedFiles, err := gitClient.GetStagedFiles()
		if err != nil {
			uiClient.ShowWarning("Could not analyze changed files for branch suggestions")
			changedFiles = []git.FileStatus{}
		}

		// Convert FileStatus to string slice for AI
		fileNames := make([]string, len(changedFiles))
		for i, file := range changedFiles {
			fileNames[i] = file.Path
		}

		// Generate branch suggestions using AI
		uiClient.ShowSpinner("Generating branch name suggestions...")
		suggestions, err := aiClient.SuggestBranchNames(commitMsg, fileNames, currentBranch)
		uiClient.HideSpinner()

		if err != nil {
			uiClient.ShowWarning(fmt.Sprintf("Could not generate branch suggestions: %v", err))

			// Fallback to manual branch name input with cancel option
			var fallbackAction string
			fallbackForm := huh.NewForm(
				huh.NewGroup(
					huh.NewSelect[string]().
						Title("AI branch suggestions failed. What would you like to do?").
						Options(
							huh.NewOption("✏️  Enter branch name manually", "manual"),
							huh.NewOption("✅ Continue on "+currentBranch, "continue"),
							huh.NewOption("❌ Cancel", "cancel"),
						).
						Value(&fallbackAction),
				),
			)

			if err := fallbackForm.Run(); err != nil {
				return fmt.Errorf("failed to show fallback options: %w", err)
			}

			switch fallbackAction {
			case "manual":
				var branchName string
				manualForm := huh.NewForm(
					huh.NewGroup(
						huh.NewInput().
							Title("Enter branch name:").
							Description("Use kebab-case format (e.g., feature/my-feature)").
							Value(&branchName).
							Placeholder("feature/my-awesome-feature"),
					),
				)

				if err := manualForm.Run(); err != nil {
					return fmt.Errorf("failed to show manual branch input: %w", err)
				}

				if strings.TrimSpace(branchName) == "" {
					uiClient.ShowInfo("Branch creation cancelled. Continuing with commit on current branch.")
					shouldCreateBranch = false
				} else {
					if err := gitClient.CreateBranch(strings.TrimSpace(branchName)); err != nil {
						return fmt.Errorf("failed to create branch: %w", err)
					}
					uiClient.ShowBranchCreationSuccess(strings.TrimSpace(branchName))
				}

			case "continue":
				uiClient.ShowInfo("Continuing with commit on current branch.")
				shouldCreateBranch = false

			case "cancel":
				return fmt.Errorf("operation cancelled")
			}
		} else {
			// Show AI-generated suggestions
			selectedBranch, isCustom, err := uiClient.ShowBranchSuggestions(suggestions)
			if err != nil {
				if strings.Contains(err.Error(), "cancelled") {
					uiClient.ShowInfo("Branch creation cancelled. Continuing with commit on current branch.")
					shouldCreateBranch = false
				} else {
					return fmt.Errorf("failed to show branch suggestions: %w", err)
				}
			} else {
				if err := gitClient.CreateBranch(selectedBranch); err != nil {
					return fmt.Errorf("failed to create branch: %w", err)
				}

				uiClient.ShowBranchCreationSuccess(selectedBranch)

				if verbose && !isCustom {
					uiClient.ShowVerboseInfo("Branch name generated by AI analysis")
				}
			}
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

// showProviderSelection shows an interactive provider selection UI
func showProviderSelection(configManager *config.Manager, uiClient *ui.Client) (string, error) {
	// Check provider availability
	providers := []ui.ProviderInfo{
		{
			Name:        "gemini",
			Description: "🔮 Google Gemini - Cloud-based AI with advanced reasoning",
			Available:   true, // Will be checked below
		},
		{
			Name:        "ollama",
			Description: "🏠 Ollama - Local AI models running on your machine",
			Available:   false, // Will be checked below
		},
	}

	// Check Gemini availability (API key configured)
	geminiKey, err := configManager.GetGeminiAPIKey()
	if err != nil || geminiKey == "" {
		providers[0].Available = false
		providers[0].Error = "API key not configured. Run: gcommit config set gemini-api-key your-key"
	}

	// Check Ollama availability
	ollamaURL, err := configManager.GetOllamaURL()
	if err != nil {
		providers[1].Available = false
		providers[1].Error = "configuration error"
	} else {
		ollamaClient := ai.NewOllama(ollamaURL, "")
		if err := ollamaClient.IsAvailable(); err != nil {
			providers[1].Available = false
			providers[1].Error = "not running. Start with: ollama serve"
		} else {
			// Check if any models are available
			models, err := ollamaClient.ListModels()
			if err != nil || len(models) == 0 {
				providers[1].Available = false
				providers[1].Error = "no models available. Pull a model with: ollama pull llama3.2"
			} else {
				providers[1].Available = true
			}
		}
	}

	// Show provider selection UI
	return uiClient.ShowProviderSelection(providers)
}
