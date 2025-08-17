package cmd

import (
	"context"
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

func ExecuteWithContext(ctx context.Context) error {
	return rootCmd.ExecuteContext(ctx)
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
	cfg, err := configManager.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	uiClient := ui.New(verbose)

	// Determine AI provider (priority: flag > interactive selection)
	provider := aiProvider
	if provider == "" {
		// Show interactive provider selection
		selectedProvider, err := showProviderSelection(configManager, uiClient)
		if err != nil {
			// Check if user cancelled the operation
			if strings.Contains(err.Error(), "operation cancelled by user") {
				uiClient.ShowInfo("Operation cancelled by user.")
				return nil
			}
			return fmt.Errorf("failed to select AI provider: %w", err)
		}
		provider = selectedProvider
	}

	// Initialize AI client based on provider
	var aiClient ai.Provider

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

	// Clean up any stale lock files
	if err := gitClient.CleanupLockFiles(); err != nil && verbose {
		uiClient.ShowVerboseInfo(fmt.Sprintf("Lock file cleanup warning: %v", err))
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
	var commitMsg string

	// Check if streaming is enabled
	if cfg.EnableStreaming {
		commitMsg, err = uiClient.StreamCommitMessage(cmd.Context(), aiClient, prompter.BuildPromptWithUserSignature(diff, prompt.GitmojiStyle, "English", userSignature))
	} else {
		uiClient.ShowSpinner("Generating commit message with AI...")
		commitMsg, err = aiClient.GenerateCommitMessage(prompter.BuildPromptWithUserSignature(diff, prompt.GitmojiStyle, "English", userSignature))
	}

	if err != nil {
		return fmt.Errorf("failed to generate commit message: %w", err)
	}

	// Show generated message (only if not streaming, as streaming already shows it)
	if !cfg.EnableStreaming {
		uiClient.ShowSuccess("Generated commit message:")
		uiClient.ShowCommitMessage(commitMsg)
	}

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
			// Skip preview if streaming was used (message already shown)
			finalMsg, action, shouldCommit, err := uiClient.ReviewCommitMessageWithOptions(commitMsg, cfg.EnableStreaming)
			if err != nil {
				// Check if user cancelled the operation
				if strings.Contains(err.Error(), "operation cancelled by user") {
					uiClient.ShowInfo("Operation cancelled by user.")
					return nil
				}
				return fmt.Errorf("failed to review commit message: %w", err)
			}

			if action == "regenerate" {
				// Regenerate the commit message with previous message context
				var newCommitMsg string

				if cfg.EnableStreaming {
					newCommitMsg, err = uiClient.StreamCommitMessage(cmd.Context(), aiClient, prompter.BuildPromptWithUserSignatureAndPrevious(diff, prompt.GitmojiStyle, "English", userSignature, commitMsg))
				} else {
					uiClient.ShowSpinner("Regenerating commit message with AI...")
					newCommitMsg, err = aiClient.GenerateCommitMessage(prompter.BuildPromptWithUserSignatureAndPrevious(diff, prompt.GitmojiStyle, "English", userSignature, commitMsg))
				}

				if err != nil {
					if !cfg.EnableStreaming {
						uiClient.HideSpinner()
					}
					uiClient.ShowError(fmt.Sprintf("❌ Failed to regenerate: %v", err))
					uiClient.ShowInfo("💡 Using previous message instead")
					break
				}

				if !cfg.EnableStreaming {
					uiClient.HideSpinner()
					uiClient.ShowSuccess("🔄 Regenerated commit message:")
					uiClient.ShowCommitMessage(newCommitMsg)
				}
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
		var suggestions []ai.BranchSuggestion

		if cfg.EnableStreaming {
			// For streaming, we get the raw JSON response and need to parse it
			jsonResponse, err := uiClient.StreamBranchSuggestions(cmd.Context(), aiClient, commitMsg, fileNames, currentBranch)
			if err != nil {
				uiClient.ShowWarning(fmt.Sprintf("Could not generate branch suggestions: %v", err))
			} else {
				// Parse the JSON response to get suggestions
				suggestions, err = ai.ParseBranchSuggestions(jsonResponse)
				if err != nil {
					uiClient.ShowWarning(fmt.Sprintf("Could not parse branch suggestions: %v", err))
				}
			}
		} else {
			uiClient.ShowSpinner("Generating branch name suggestions...")
			suggestions, err = aiClient.SuggestBranchNames(commitMsg, fileNames, currentBranch)
			uiClient.HideSpinner()
		}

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

	// Check if we should offer merge options (only if we're on a feature branch)
	if !isOnMain {
		// Determine target branch for merge
		targetBranch := "main"
		for _, mainBranch := range branchConfig.MainBranches {
			// Check if this main branch exists without switching to it
			if gitClient.BranchExists(mainBranch) {
				targetBranch = mainBranch
				break
			}
		}

		// Get merge information
		mergeInfo, err := gitClient.GetMergeInfo(targetBranch)
		if err == nil && mergeInfo.CommitsAhead > 0 {
			// Show merge prompt
			action, err := uiClient.ShowMergePrompt(mergeInfo)
			if err == nil {
				switch action {
				case "merge_delete", "merge_keep":
					if err := handleMergeFlow(uiClient, gitClient, aiClient, mergeInfo, action == "merge_delete", verbose); err != nil {
						uiClient.ShowError(fmt.Sprintf("Merge failed: %v", err))
					}
				case "copy_command":
					// Show strategy selection first
					options := gitClient.GetMergeOptions(mergeInfo)
					strategy, err := uiClient.ShowMergeStrategySelection(options)
					if err == nil {
						uiClient.ShowMergeCommandCopy(mergeInfo.SourceBranch, mergeInfo.TargetBranch, strategy)
					}
				case "preview":
					uiClient.ShowMergePreview(mergeInfo)
				case "cancel":
					// Continue with normal flow
				}
			}
		}
	}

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

// handleMergeFlow handles the complete merge workflow
func handleMergeFlow(uiClient *ui.Client, gitClient *git.Client, aiClient ai.Provider, mergeInfo *git.MergeInfo, deleteBranch bool, verbose bool) error {
	// Show merge strategy selection
	options := gitClient.GetMergeOptions(mergeInfo)
	strategy, err := uiClient.ShowMergeStrategySelection(options)
	if err != nil {
		return fmt.Errorf("merge strategy selection failed: %w", err)
	}

	// Generate AI merge message for non-fast-forward merges
	var mergeMessage string
	if strategy != git.MergeStrategyFastForward {
		uiClient.ShowSpinner("Generating merge commit message...")
		mergeMessage, err = aiClient.GenerateMergeMessage(
			mergeInfo.SourceBranch,
			mergeInfo.TargetBranch,
			mergeInfo.FilesChanged,
			mergeInfo.CommitsAhead,
		)
		uiClient.HideSpinner()

		if err != nil {
			if verbose {
				uiClient.ShowVerboseInfo(fmt.Sprintf("AI merge message generation failed: %v", err))
			}
			// Fallback to default merge message
			mergeMessage = fmt.Sprintf("Merge %s into %s", mergeInfo.SourceBranch, mergeInfo.TargetBranch)
		} else {
			uiClient.ShowSuccess("Generated merge commit message:")
			uiClient.ShowCommitMessage(mergeMessage)
		}
	}

	// Check for conflicts before merging
	if mergeInfo.HasConflicts {
		action, err := uiClient.ShowMergeConflicts(mergeInfo.ConflictFiles)
		if err != nil {
			return fmt.Errorf("conflict resolution failed: %w", err)
		}

		switch action {
		case "abort":
			return fmt.Errorf("merge aborted due to conflicts")
		case "guide":
			uiClient.ShowInfo("🛠️  Conflict Resolution Guide:")
			uiClient.ShowInfo("1. Manually edit conflicted files to resolve conflicts")
			uiClient.ShowInfo("2. Remove conflict markers (<<<<<<< ======= >>>>>>>)")
			uiClient.ShowInfo("3. Stage resolved files: git add <file>")
			uiClient.ShowInfo("4. Run gcommit again to retry the merge")
			return fmt.Errorf("manual conflict resolution required")
		case "show_files":
			uiClient.ShowInfo("📝 Conflicted files:")
			for _, file := range mergeInfo.ConflictFiles {
				uiClient.ShowInfo(fmt.Sprintf("  ⚠️  %s", file))
			}
			return fmt.Errorf("manual conflict resolution required")
		case "retry":
			// Continue with merge attempt
		}
	}

	// Perform the merge
	uiClient.ShowSpinner(fmt.Sprintf("Merging %s into %s...", mergeInfo.SourceBranch, mergeInfo.TargetBranch))
	err = gitClient.ExecuteMerge(strategy, mergeInfo.SourceBranch, mergeInfo.TargetBranch, mergeMessage)
	uiClient.HideSpinner()

	if err != nil {
		return fmt.Errorf("merge execution failed: %w", err)
	}

	// Show merge success
	uiClient.ShowMergeSuccess(mergeInfo.SourceBranch, mergeInfo.TargetBranch, strategy)

	// Handle post-merge actions
	postActions, err := uiClient.ShowPostMergeActions(mergeInfo.SourceBranch, mergeInfo.TargetBranch)
	if err != nil {
		if verbose {
			uiClient.ShowVerboseInfo(fmt.Sprintf("Post-merge actions selection failed: %v", err))
		}
		// Continue without post-merge actions
	} else {
		for _, action := range postActions {
			switch action {
			case "push":
				uiClient.ShowSpinner("Pushing merged changes to origin...")
				if err := gitClient.Push(); err != nil {
					uiClient.HideSpinner()
					uiClient.ShowWarning(fmt.Sprintf("Failed to push: %v", err))
				} else {
					uiClient.HideSpinner()
					uiClient.ShowSuccess("🚀 Pushed merged changes to origin!")
				}

			case "delete_local":
				if deleteBranch {
					if err := gitClient.DeleteBranch(mergeInfo.SourceBranch, false); err != nil {
						uiClient.ShowWarning(fmt.Sprintf("Failed to delete local branch: %v", err))
					} else {
						uiClient.ShowSuccess(fmt.Sprintf("🗑️  Deleted local branch: %s", mergeInfo.SourceBranch))
					}
				}

			case "delete_remote":
				if err := gitClient.DeleteRemoteBranch(mergeInfo.SourceBranch); err != nil {
					uiClient.ShowWarning(fmt.Sprintf("Failed to delete remote branch: %v", err))
				} else {
					uiClient.ShowSuccess(fmt.Sprintf("🌐 Deleted remote branch: %s", mergeInfo.SourceBranch))
				}

			case "create_tag":
				var tagName string
				uiClient.ShowInfo("Enter tag name (e.g., v1.0.0):")
				fmt.Print("Tag name: ")
				fmt.Scanln(&tagName)
				if tagName != "" {
					tagMessage := fmt.Sprintf("Release %s", tagName)
					if err := gitClient.CreateTag(tagName, tagMessage); err != nil {
						uiClient.ShowWarning(fmt.Sprintf("Failed to create tag: %v", err))
					} else {
						uiClient.ShowSuccess(fmt.Sprintf("🏷️  Created tag: %s", tagName))
					}
				}

			case "generate_summary":
				summary := fmt.Sprintf(`🎉 Merge Summary

**Merged:** %s → %s
**Strategy:** %s
**Commits:** %d
**Files Changed:** %d

**Changed Files:**
%s

**Merge Message:**
%s`,
					mergeInfo.SourceBranch, mergeInfo.TargetBranch,
					strategy, mergeInfo.CommitsAhead, len(mergeInfo.FilesChanged),
					strings.Join(mergeInfo.FilesChanged, "\n"), mergeMessage)

				if err := uiClient.CopyToClipboard(summary); err != nil {
					uiClient.ShowWarning("Failed to copy summary to clipboard")
					uiClient.ShowInfo("Merge Summary:")
					uiClient.ShowInfo(summary)
				} else {
					uiClient.ShowSuccess("📋 Merge summary copied to clipboard!")
				}
			}
		}
	}

	return nil
}
