package cmd

import (
	"fmt"

	"gcommit/internal/config"
	"gcommit/internal/ui"

	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage gcommit configuration",
	Long: `Manage gcommit configuration settings like API keys.

Examples:
  gcommit config set gemini-api-key your-gemini-api-key
  gcommit config get gemini-api-key
  gcommit config show
  gcommit config delete`,
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Long: `Set a configuration value.

Available keys:
  gemini-api-key    Google Gemini API key
  ollama-url        Ollama base URL (default: http://localhost:11434)
  enable-streaming  Enable real-time streaming for AI responses (true/false)
  user.name         Git user name for Signed-off-by
  user.email        Git user email for Signed-off-by

Examples:
  gcommit config set gemini-api-key your-gemini-api-key
  gcommit config set ollama-url http://localhost:11434
  gcommit config set enable-streaming true
  gcommit config set user.name "Your Name"
  gcommit config set user.email "your.email@example.com"`,
	Args: cobra.ExactArgs(2),
	RunE: runConfigSet,
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get a configuration value",
	Long: `Get a configuration value.

Available keys:
  gemini-api-key    Google Gemini API key
  ollama-url        Ollama base URL
  enable-streaming  Enable real-time streaming for AI responses
  user.name         Git user name for Signed-off-by
  user.email        Git user email for Signed-off-by

Examples:
  gcommit config get gemini-api-key
  gcommit config get ollama-url
  gcommit config get enable-streaming
  gcommit config get user.name`,
	Args: cobra.ExactArgs(1),
	RunE: runConfigGet,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show all configuration",
	Long:  `Show all configuration settings.`,
	RunE:  runConfigShow,
}

var configDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete configuration file",
	Long:  `Delete the configuration file and all settings.`,
	RunE:  runConfigDelete,
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configDeleteCmd)
}

func runConfigSet(cmd *cobra.Command, args []string) error {
	key := args[0]
	value := args[1]

	configManager := config.New()
	uiClient := ui.New(verbose)

	switch key {
	case "gemini-api-key":
		if err := configManager.SetGeminiAPIKey(value); err != nil {
			return fmt.Errorf("failed to set Gemini API key: %w", err)
		}
		uiClient.ShowSuccess(fmt.Sprintf("Gemini API key saved to %s", configManager.GetConfigPath()))
	case "ollama-url":
		if err := configManager.SetOllamaURL(value); err != nil {
			return fmt.Errorf("failed to set Ollama URL: %w", err)
		}
		uiClient.ShowSuccess(fmt.Sprintf("Ollama URL set to %s", value))
	case "enable-streaming":
		var enabled bool
		switch value {
		case "true", "1", "yes", "on":
			enabled = true
		case "false", "0", "no", "off":
			enabled = false
		default:
			return fmt.Errorf("invalid value for enable-streaming: %s (use true/false)", value)
		}
		if err := configManager.SetEnableStreaming(enabled); err != nil {
			return fmt.Errorf("failed to set streaming configuration: %w", err)
		}
		uiClient.ShowSuccess(fmt.Sprintf("Streaming %s", map[bool]string{true: "enabled", false: "disabled"}[enabled]))
	case "user.name":
		// Get current email to preserve it
		_, currentEmail, _ := configManager.GetUserInfo()
		if err := configManager.SetUserInfo(value, currentEmail); err != nil {
			return fmt.Errorf("failed to set user name: %w", err)
		}
		uiClient.ShowSuccess(fmt.Sprintf("User name saved to %s", configManager.GetConfigPath()))
	case "user.email":
		// Get current name to preserve it
		currentName, _, _ := configManager.GetUserInfo()
		if err := configManager.SetUserInfo(currentName, value); err != nil {
			return fmt.Errorf("failed to set user email: %w", err)
		}
		uiClient.ShowSuccess(fmt.Sprintf("User email saved to %s", configManager.GetConfigPath()))
	default:
		return fmt.Errorf("unknown config key: %s", key)
	}

	return nil
}

func runConfigGet(cmd *cobra.Command, args []string) error {
	key := args[0]

	configManager := config.New()

	switch key {
	case "gemini-api-key":
		apiKey, err := configManager.GetGeminiAPIKey()
		if err != nil {
			return fmt.Errorf("failed to get Gemini API key: %w", err)
		}

		if apiKey == "" {
			fmt.Println("Gemini API key not set")
		} else {
			// Mask the API key for security (show first 8 chars + asterisks)
			if len(apiKey) > 8 {
				fmt.Printf("Gemini API key: %s%s\n", apiKey[:8], "***************")
			} else {
				fmt.Println("Gemini API key: ***************")
			}
		}
	case "ollama-url":
		url, err := configManager.GetOllamaURL()
		if err != nil {
			return fmt.Errorf("failed to get Ollama URL: %w", err)
		}
		fmt.Printf("Ollama URL: %s\n", url)
	case "enable-streaming":
		enabled, err := configManager.GetEnableStreaming()
		if err != nil {
			return fmt.Errorf("failed to get streaming configuration: %w", err)
		}
		fmt.Printf("Streaming enabled: %t\n", enabled)
	case "user.name":
		name, _, err := configManager.GetUserInfo()
		if err != nil {
			return fmt.Errorf("failed to get user info: %w", err)
		}
		if name == "" {
			fmt.Println("User name not set")
		} else {
			fmt.Printf("User name: %s\n", name)
		}
	case "user.email":
		_, email, err := configManager.GetUserInfo()
		if err != nil {
			return fmt.Errorf("failed to get user info: %w", err)
		}
		if email == "" {
			fmt.Println("User email not set")
		} else {
			fmt.Printf("User email: %s\n", email)
		}
	default:
		return fmt.Errorf("unknown config key: %s", key)
	}

	return nil
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	configManager := config.New()
	uiClient := ui.New(verbose)

	if !configManager.ConfigExists() {
		uiClient.ShowInfo("No configuration file found")
		uiClient.ShowInfo(fmt.Sprintf("Config would be stored at: %s", configManager.GetConfigPath()))
		return nil
	}

	config, err := configManager.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Printf("Configuration file: %s\n\n", configManager.GetConfigPath())

	// Gemini API Key
	geminiKey := config.GeminiAPIKey
	if geminiKey == "" {
		fmt.Println("Gemini API key: not set")
	} else {
		// Mask the API key for security
		if len(geminiKey) > 8 {
			fmt.Printf("Gemini API key: %s%s\n", geminiKey[:8], "***************")
		} else {
			fmt.Println("Gemini API key: ***************")
		}
	}

	// Ollama Configuration
	ollamaURL := config.OllamaURL
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434" // Default
	}
	fmt.Printf("Ollama URL: %s\n", ollamaURL)

	// Streaming Configuration
	fmt.Printf("Streaming enabled: %t\n", config.EnableStreaming)

	// User Information
	if config.UserName == "" {
		fmt.Println("User name: not set")
	} else {
		fmt.Printf("User name: %s\n", config.UserName)
	}

	if config.UserEmail == "" {
		fmt.Println("User email: not set")
	} else {
		fmt.Printf("User email: %s\n", config.UserEmail)
	}

	return nil
}

func runConfigDelete(cmd *cobra.Command, args []string) error {
	configManager := config.New()
	uiClient := ui.New(verbose)

	if !configManager.ConfigExists() {
		uiClient.ShowInfo("No configuration file to delete")
		return nil
	}

	// Ask for confirmation
	confirm, err := uiClient.ConfirmAction("Are you sure you want to delete the configuration file?")
	if err != nil {
		return fmt.Errorf("failed to get confirmation: %w", err)
	}

	if !confirm {
		uiClient.ShowInfo("Configuration deletion cancelled")
		return nil
	}

	if err := configManager.DeleteConfig(); err != nil {
		return fmt.Errorf("failed to delete config: %w", err)
	}

	uiClient.ShowSuccess("Configuration file deleted")
	return nil
}
