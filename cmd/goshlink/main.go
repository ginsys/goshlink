// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/ginsys/goshlink/internal/config"
	"github.com/ginsys/goshlink/internal/output"
	"github.com/ginsys/goshlink/internal/shlink"
	"github.com/spf13/cobra"
)

var (
	// version is set via ldflags during build
	version = "dev"

	cfg *config.Config

	// Global flags
	flagBaseURL       string
	flagAPIKey        string
	flagDefaultDomain string
	flagOutput        string

	// Command-specific flags
	flagDomain string
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:     "goshlink",
	Short:   "Manage Shlink short URLs via REST API v3",
	Long:    "A CLI tool to create and list short URLs using a Shlink instance.",
	Version: version,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip config loading for commands that don't need it
		if cmd.Name() == "completion" || cmd.Name() == "help" || cmd.Name() == "config" {
			return nil
		}

		// Load configuration
		var err error
		cfg, err = config.Load()
		if err != nil {
			return fmt.Errorf("loading configuration: %w", err)
		}

		// Merge CLI flags
		cfg.Merge(flagBaseURL, flagAPIKey, flagDefaultDomain)

		// Validate configuration
		if err := cfg.Validate(); err != nil {
			return err
		}

		return nil
	},
}

var createCmd = &cobra.Command{
	Use:     "create <path> <long-url>",
	Aliases: []string{"c"},
	Short:   "Create a new short URL",
	Long: `Create a new short URL with a custom slug/path.

Examples:
  goshlink create mylink https://example.com
  goshlink c mylink https://example.com
  goshlink create --domain work mylink https://example.com
  goshlink create reports/q1 https://example.com/reports/2024-q1`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := args[0]
		longURL := args[1]

		// Validate path
		if path == "" {
			return fmt.Errorf("path cannot be empty")
		}
		if strings.HasPrefix(path, "/") {
			return fmt.Errorf("path must not start with '/'")
		}

		// Resolve domain
		domain := flagDomain
		if domain == "" {
			domain = cfg.DefaultDomain
		} else {
			// Resolve alias if needed
			resolvedDomain, err := cfg.ResolveDomain(domain)
			if err != nil {
				return err
			}
			domain = resolvedDomain
		}

		// Create Shlink client
		client := shlink.NewClient(cfg.BaseURL, cfg.APIKey)

		// Create request
		req := shlink.CreateRequest{
			LongURL:    longURL,
			CustomSlug: path,
			Domain:     domain,
		}

		// Execute create
		ctx := context.Background()
		shortURL, err := client.Create(ctx, req)
		if err != nil {
			return fmt.Errorf("creating short URL: %w", err)
		}

		// Determine output mode
		mode, err := getOutputMode()
		if err != nil {
			return err
		}

		// Print result
		return output.PrintCreate(mode, shortURL)
	},
}

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"l", "ls"},
	Short:   "List all short URLs",
	Long: `List all short URLs from the Shlink instance.
Automatically fetches all pages.

Examples:
  goshlink list
  goshlink l
  goshlink list --domain prod
  goshlink list --output json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Resolve domain filter if provided
		domain := ""
		if flagDomain != "" {
			resolvedDomain, err := cfg.ResolveDomain(flagDomain)
			if err != nil {
				return err
			}
			domain = resolvedDomain
		}

		// Create Shlink client
		client := shlink.NewClient(cfg.BaseURL, cfg.APIKey)

		// Execute list
		ctx := context.Background()
		shortURLs, err := client.List(ctx, domain)
		if err != nil {
			return fmt.Errorf("listing short URLs: %w", err)
		}

		// Determine output mode
		mode, err := getOutputMode()
		if err != nil {
			return err
		}

		// Print result
		return output.PrintList(mode, shortURLs, cfg.ListSort)
	},
}

var configCmd = &cobra.Command{
	Use:     "config",
	Aliases: []string{"cf"},
	Short:   "Interactively create or update configuration",
	Long: `Interactively prompts for configuration settings and saves to ~/.config/goshlink/config.toml.

If the configuration file already exists, current values will be shown as defaults.

Examples:
  goshlink config`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runConfigWizard()
	},
}

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion script",
	Long: `Generate shell completion script for goshlink.

To load completions:

Bash:
  $ source <(goshlink completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ goshlink completion bash > /etc/bash_completion.d/goshlink
  # macOS:
  $ goshlink completion bash > $(brew --prefix)/etc/bash_completion.d/goshlink

Zsh:
  # If shell completion is not already enabled in your environment,
  # you will need to enable it.  You can execute the following once:
  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ goshlink completion zsh > "${fpath[1]}/_goshlink"

  # You will need to start a new shell for this setup to take effect.

Fish:
  $ goshlink completion fish | source

  # To load completions for each session, execute once:
  $ goshlink completion fish > ~/.config/fish/completions/goshlink.fish

PowerShell:
  PS> goshlink completion powershell | Out-String | Invoke-Expression

  # To load completions for every new session, run:
  PS> goshlink completion powershell > goshlink.ps1
  # and source this file from your PowerShell profile.
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.ExactValidArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			return rootCmd.GenBashCompletion(os.Stdout)
		case "zsh":
			return rootCmd.GenZshCompletion(os.Stdout)
		case "fish":
			return rootCmd.GenFishCompletion(os.Stdout, true)
		case "powershell":
			return rootCmd.GenPowerShellCompletionWithDesc(os.Stdout)
		default:
			return fmt.Errorf("unsupported shell: %s", args[0])
		}
	},
}

func init() {
	// Persistent flags (available to all commands)
	rootCmd.PersistentFlags().StringVarP(&flagBaseURL, "base-url", "b", "", "Shlink base URL (scheme + host + optional subpath)")
	rootCmd.PersistentFlags().StringVarP(&flagAPIKey, "api-key", "k", "", "Shlink API key")
	rootCmd.PersistentFlags().StringVarP(&flagDefaultDomain, "default-domain", "d", "", "Default domain for short URLs")
	rootCmd.PersistentFlags().StringVarP(&flagOutput, "output", "o", "", "Output mode: plain or json (auto-detected if not specified)")

	// Create command flags
	createCmd.Flags().StringVarP(&flagDomain, "domain", "D", "", "Domain or alias for the short URL (uses default_domain if not specified)")

	// List command flags
	listCmd.Flags().StringVarP(&flagDomain, "domain", "D", "", "Filter by domain or alias")

	// Add commands
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(completionCmd)
}

// getOutputMode determines the output mode from flag or auto-detection
func getOutputMode() (output.OutputMode, error) {
	if flagOutput == "" {
		return output.DefaultMode(), nil
	}
	return output.ParseMode(flagOutput)
}

// runConfigWizard runs the interactive configuration wizard
func runConfigWizard() error {
	scanner := bufio.NewScanner(os.Stdin)

	// Determine config path
	configPath := config.GetConfigPath()

	// Load existing config if available
	var existingConfig config.Config
	if _, err := os.Stat(configPath); err == nil {
		// Config exists, load it
		if cfg, err := config.Load(); err == nil {
			existingConfig = *cfg
		}
	}

	fmt.Println("Configure goshlink")
	fmt.Println("==================")
	fmt.Println()

	// Prompt for base_url
	baseURL := promptWithDefault(scanner, "Shlink base URL", existingConfig.BaseURL)

	// Prompt for api_key
	apiKey := promptWithDefault(scanner, "API key", existingConfig.APIKey)

	// Prompt for default_domain
	defaultDomain := promptWithDefault(scanner, "Default domain", existingConfig.DefaultDomain)

	// Domain aliases
	domains := make(map[string]string)
	if existingConfig.Domains != nil {
		domains = existingConfig.Domains
	}

	fmt.Println()
	if promptYesNo(scanner, "Add/modify domain aliases?", len(domains) == 0) {
		for {
			fmt.Println()
			aliasName := prompt(scanner, "Alias name (empty to finish)")
			if aliasName == "" {
				break
			}

			defaultValue := ""
			if existing, ok := domains[aliasName]; ok {
				defaultValue = existing
			}

			domain := promptWithDefault(scanner, fmt.Sprintf("Domain for '%s'", aliasName), defaultValue)
			domains[aliasName] = domain

			if !promptYesNo(scanner, "Add another?", false) {
				break
			}
		}
	}

	// Preserve existing list_sort or use default
	listSort := existingConfig.ListSort
	if listSort == "" {
		listSort = "domain,path"
	}

	// Build config structure for TOML output
	configData := struct {
		BaseURL       string            `toml:"base_url"`
		APIKey        string            `toml:"api_key"`
		DefaultDomain string            `toml:"default_domain"`
		ListSort      string            `toml:"list_sort"`
		Domains       map[string]string `toml:"domains"`
	}{
		BaseURL:       baseURL,
		APIKey:        apiKey,
		DefaultDomain: defaultDomain,
		ListSort:      listSort,
		Domains:       domains,
	}

	// Create config directory if it doesn't exist
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	// Write config file with restrictive permissions (API key inside)
	f, err := os.OpenFile(configPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("creating config file: %w", err)
	}
	defer f.Close()

	encoder := toml.NewEncoder(f)
	if err := encoder.Encode(configData); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	fmt.Println()
	fmt.Printf("Configuration saved to %s\n", configPath)

	return nil
}

// prompt prompts the user for input
func prompt(scanner *bufio.Scanner, message string) string {
	fmt.Printf("%s: ", message)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

// promptWithDefault prompts with a default value
func promptWithDefault(scanner *bufio.Scanner, message, defaultValue string) string {
	if defaultValue != "" {
		fmt.Printf("%s [%s]: ", message, defaultValue)
	} else {
		fmt.Printf("%s: ", message)
	}

	scanner.Scan()
	value := strings.TrimSpace(scanner.Text())

	if value == "" && defaultValue != "" {
		return defaultValue
	}

	return value
}

// promptYesNo prompts for yes/no answer
func promptYesNo(scanner *bufio.Scanner, message string, defaultYes bool) bool {
	var prompt string
	if defaultYes {
		prompt = fmt.Sprintf("%s [Y/n]: ", message)
	} else {
		prompt = fmt.Sprintf("%s [y/N]: ", message)
	}

	fmt.Print(prompt)
	scanner.Scan()
	answer := strings.ToLower(strings.TrimSpace(scanner.Text()))

	if answer == "" {
		return defaultYes
	}

	return answer == "y" || answer == "yes"
}
