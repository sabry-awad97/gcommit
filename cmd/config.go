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
  gcommit config set api-key your-gemini-api-key
  gcommit config get api-key
  gcommit config show
  gcommit config delete`,
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Long: `Set a configuration value.

Available keys:
  api-key      Google Gemini API key
  user.name    Git user name for Signed-off-by
  user.email   Git user email for Signed-off-by

Examples:
  gcommit config set api-key your-gemini-api-key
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
  api-key      Google Gemini API key
  user.name    Git user name for Signed-off-by
  user.email   Git user email for Signed-off-by

Examples:
  gcommit config get api-key
  gcommit config get user.name
  gcommit config get user.email`,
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
	case "api-key":
		if err := configManager.SetAPIKey(value); err != nil {
			return fmt.Errorf("failed to set API key: %w", err)
		}
		uiClient.ShowSuccess(fmt.Sprintf("API key saved to %s", configManager.GetConfigPath()))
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
	case "api-key":
		apiKey, err := configManager.GetAPIKey()
		if err != nil {
			return fmt.Errorf("failed to get API key: %w", err)
		}

		if apiKey == "" {
			fmt.Println("API key not set")
		} else {
			// Mask the API key for security (show first 8 chars + asterisks)
			if len(apiKey) > 8 {
				fmt.Printf("API key: %s%s\n", apiKey[:8], "***************")
			} else {
				fmt.Println("API key: ***************")
			}
		}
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

	if config.APIKey == "" {
		fmt.Println("API key: not set")
	} else {
		// Mask the API key for security
		if len(config.APIKey) > 8 {
			fmt.Printf("API key: %s%s\n", config.APIKey[:8], "***************")
		} else {
			fmt.Println("API key: ***************")
		}
	}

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
