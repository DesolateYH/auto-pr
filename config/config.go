package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CopilotAPIConfig Copilot API配置
type CopilotAPIConfig struct {
	Enabled bool   `json:"enabled"`
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key"`
	Timeout int    `json:"timeout"`
}

type Config struct {
	GitHub struct {
		Token   string `json:"token"`
		BaseURL string `json:"base_url"`
		Timeout int    `json:"timeout"`
	} `json:"github"`

	Claude struct {
		AnalysisPrompt string           `json:"analysis_prompt"`
		OutputFormat   string           `json:"output_format"`
		Timeout        int              `json:"timeout"`
		CopilotAPI     CopilotAPIConfig `json:"copilot_api"`
	} `json:"claude"`

	Analysis struct {
		Scope           string   `json:"scope"`
		MaxFiles        int      `json:"max_files"`
		ExcludePatterns []string `json:"exclude_patterns"`
	} `json:"analysis"`

	PR struct {
		CreateDrafts    bool   `json:"create_drafts"`
		BranchPrefix    string `json:"branch_prefix"`
		PRTitleTemplate string `json:"pr_title_template"`
		PRBodyTemplate  string `json:"pr_body_template"`
	} `json:"pr"`

	General struct {
		LogLevel    string `json:"log_level"`
		TempDir     string `json:"temp_dir"`
		CleanupTemp bool   `json:"cleanup_temp"`
	} `json:"general"`
}

var defaultConfig = Config{
	GitHub: struct {
		Token   string `json:"token"`
		BaseURL string `json:"base_url"`
		Timeout int    `json:"timeout"`
	}{
		BaseURL: "https://api.github.com",
		Timeout: 30000,
	},

	Claude: struct {
		AnalysisPrompt string           `json:"analysis_prompt"`
		OutputFormat   string           `json:"output_format"`
		Timeout        int              `json:"timeout"`
		CopilotAPI     CopilotAPIConfig `json:"copilot_api"`
	}{
		AnalysisPrompt: "Please analyze this repository for potential optimizations, bugs, security vulnerabilities, performance issues, and code improvements. Provide specific, actionable suggestions with file paths and code examples where applicable.",
		OutputFormat:   "json",
		Timeout:        60000,
		CopilotAPI: CopilotAPIConfig{
			Enabled: false,
			BaseURL: "http://localhost:4141",
			APIKey:  "dummy",
			Timeout: 300,
		},
	},

	Analysis: struct {
		Scope           string   `json:"scope"`
		MaxFiles        int      `json:"max_files"`
		ExcludePatterns []string `json:"exclude_patterns"`
	}{
		Scope:    "comprehensive",
		MaxFiles: 100,
		ExcludePatterns: []string{
			"*.log",
			"*.tmp",
			"node_modules/*",
			".git/*",
			"vendor/*",
			"*.min.js",
			"*.min.css",
		},
	},

	PR: struct {
		CreateDrafts    bool   `json:"create_drafts"`
		BranchPrefix    string `json:"branch_prefix"`
		PRTitleTemplate string `json:"pr_title_template"`
		PRBodyTemplate  string `json:"pr_body_template"`
	}{
		CreateDrafts:    true,
		BranchPrefix:    "auto-pr/",
		PRTitleTemplate: "Auto-PR: {{.Category}} - {{.Description}}",
		PRBodyTemplate:  "## Summary\n\n{{.Summary}}\n\n## Changes\n\n{{.Changes}}\n\n## Testing\n\n{{.Testing}}\n\n---\n\n🤖 Generated with [auto-pr](https://github.com/yourusername/auto-pr)",
	},

	General: struct {
		LogLevel    string `json:"log_level"`
		TempDir     string `json:"temp_dir"`
		CleanupTemp bool   `json:"cleanup_temp"`
	}{
		LogLevel:    "info",
		TempDir:     filepath.Join(os.TempDir(), "auto-pr"),
		CleanupTemp: true,
	},
}

// readGitHubTokenFromFile reads the GitHub token from .github_token file
func readGitHubTokenFromFile() (string, error) {
	tokenFile := ".github_token"

	// Check if file exists
	if _, err := os.Stat(tokenFile); os.IsNotExist(err) {
		return "", fmt.Errorf("token file %s does not exist", tokenFile)
	}

	// Read file content
	content, err := os.ReadFile(tokenFile)
	if err != nil {
		return "", fmt.Errorf("failed to read token file %s: %w", tokenFile, err)
	}

	// Trim whitespace and newlines
	token := strings.TrimSpace(string(content))

	// Validate token is not empty
	if token == "" {
		return "", fmt.Errorf("token file %s is empty", tokenFile)
	}

	return token, nil
}

func Load(configPath string) (*Config, error) {
	config := &Config{}

	// Start with defaults
	*config = defaultConfig

	// Load from file if exists
	if configPath != "" {
		if _, err := os.Stat(configPath); err == nil {
			file, err := os.ReadFile(configPath)
			if err != nil {
				return nil, fmt.Errorf("failed to read config file: %w", err)
			}

			if err := json.Unmarshal(file, config); err != nil {
				return nil, fmt.Errorf("failed to parse config file: %w", err)
			}
		}
	}

	// Override with environment variables
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		config.GitHub.Token = token
	}

	// Read from .github_token file if token is still empty
	if config.GitHub.Token == "" {
		if token, err := readGitHubTokenFromFile(); err == nil && token != "" {
			config.GitHub.Token = token
		}
	}

	if tempDir := os.Getenv("AUTO_PR_TEMP_DIR"); tempDir != "" {
		config.General.TempDir = tempDir
	}

	if logLevel := os.Getenv("AUTO_PR_LOG_LEVEL"); logLevel != "" {
		config.General.LogLevel = logLevel
	}

	// Validate required fields
	if config.GitHub.Token == "" {
		return nil, fmt.Errorf("GitHub token is required (set via config or GITHUB_TOKEN environment variable)")
	}

	return config, nil
}

func (c *Config) Save(configPath string) error {
	file, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if err := os.WriteFile(configPath, file, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

func (c *Config) Validate() error {
	if c.GitHub.Token == "" {
		return fmt.Errorf("GitHub token is required")
	}

	if c.GitHub.Timeout <= 0 {
		return fmt.Errorf("GitHub timeout must be positive")
	}

	if c.Claude.Timeout <= 0 {
		return fmt.Errorf("Claude timeout must be positive")
	}

	if c.Analysis.MaxFiles <= 0 {
		return fmt.Errorf("analysis max_files must be positive")
	}

	return nil
}
