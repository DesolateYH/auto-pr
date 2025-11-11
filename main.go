package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"auto-pr/analyzer"
	"auto-pr/claude"
	"auto-pr/config"
	"auto-pr/github"
	"auto-pr/pr"
)

var (
	version      = "1.0.0"
	configPath   string
	repoURL      string
	scope        string
	dryRun       bool
	createDrafts bool
	verbose      bool
	showVersion  bool
)

func main() {
	// Define command line flags
	flag.StringVar(&configPath, "config", "", "Path to configuration file")
	flag.StringVar(&repoURL, "repo", "", "GitHub repository URL (owner/repo or full URL)")
	flag.StringVar(&scope, "scope", "comprehensive", "Analysis scope (comprehensive, security, performance, code_quality, dependencies)")
	flag.BoolVar(&dryRun, "dry-run", false, "Run analysis without creating PRs")
	flag.BoolVar(&createDrafts, "draft", true, "Create draft PRs")
	flag.BoolVar(&verbose, "verbose", false, "Enable verbose logging")
	flag.BoolVar(&showVersion, "version", false, "Show version information")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Auto-PR - Automated Pull Request Creator using Claude Code\n\n")
		fmt.Fprintf(os.Stderr, "Version: %s\n\n", version)
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, `
Examples:
  # Analyze repository and create draft PRs
  %s -repo https://github.com/owner/repo

  # Security-focused analysis only
  %s -repo owner/repo -scope security -dry-run

  # Create regular (non-draft) PRs
  %s -repo owner/repo -draft=false

  # Use custom configuration
  %s -repo owner/repo -config ./config.json

Environment Variables:
  GITHUB_TOKEN      GitHub personal access token (optional, can also use .github_token file)
  AUTO_PR_LOG_LEVEL Log level (debug, info, warn, error)
  AUTO_PR_TEMP_DIR  Temporary directory for repository clones

GitHub Token Sources (in order of priority):
  1. GITHUB_TOKEN environment variable
  2. Token from configuration file
  3. .github_token file in project root

`, os.Args[0], os.Args[0], os.Args[0], os.Args[0])
	}

	flag.Parse()

	if showVersion {
		fmt.Printf("Auto-PR v%s\n", version)
		os.Exit(0)
	}

	// Validate required arguments
	if repoURL == "" {
		fmt.Fprintf(os.Stderr, "Error: Repository URL is required\n\n")
		flag.Usage()
		os.Exit(1)
	}

	// Setup logging
	logLevel := "info"
	if verbose {
		logLevel = "debug"
	}
	if envLevel := os.Getenv("AUTO_PR_LOG_LEVEL"); envLevel != "" {
		logLevel = envLevel
	}

	setupLogging(logLevel)

	log.Printf("Starting Auto-PR v%s", version)
	log.Printf("Repository: %s", repoURL)
	log.Printf("Scope: %s", scope)
	log.Printf("Dry run: %t", dryRun)

	// Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set environment variables for Copilot API if enabled in config
	if cfg.Claude.CopilotAPI.Enabled {
		os.Setenv("USE_COPILOT_API", "true")
		if cfg.Claude.CopilotAPI.BaseURL != "" {
			os.Setenv("COPILOT_API_URL", cfg.Claude.CopilotAPI.BaseURL)
		}
		if cfg.Claude.CopilotAPI.APIKey != "" {
			os.Setenv("COPILOT_API_KEY", cfg.Claude.CopilotAPI.APIKey)
		}
		log.Printf("🚀 Copilot API enabled from config - Base URL: %s", cfg.Claude.CopilotAPI.BaseURL)
	}

	// Override configuration with command line arguments
	if scope != "comprehensive" {
		cfg.Analysis.Scope = scope
	}
	cfg.PR.CreateDrafts = createDrafts

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	log.Printf("Configuration loaded successfully")

	// Initialize clients
	ghClient := github.NewClient(
		cfg.GitHub.Token,
		cfg.GitHub.Timeout,
		cfg.General.TempDir,
		cfg.General.CleanupTemp,
	)

	claudeClient := claude.NewClient(
		cfg.Claude.AnalysisPrompt,
		cfg.Claude.OutputFormat,
		cfg.Claude.Timeout,
	)

	// Initialize components
	analyzer := analyzer.NewAnalyzer(cfg, ghClient, claudeClient)
	prCreator := pr.NewPRCreator(cfg, ghClient)

	// Validate analysis environment
	log.Printf("Validating analysis environment...")
	if err := analyzer.ValidateAnalysisEnvironment(); err != nil {
		log.Fatalf("Analysis environment validation failed: %v", err)
	}

	// Perform analysis
	log.Printf("Starting repository analysis...")
	report, err := analyzer.AnalyzeRepository(repoURL)
	if err != nil {
		log.Fatalf("Repository analysis failed: %v", err)
	}

	// Print analysis summary
	printAnalysisSummary(report)

	if len(report.Results) == 0 {
		log.Printf("No issues found. No PRs will be created.")
		os.Exit(0)
	}

	if dryRun {
		log.Printf("Dry run mode: No PRs will be created")
		printDryRunSummary(report)
		os.Exit(0)
	}

	// Create pull requests
	log.Printf("Creating %d pull requests...", len(report.Results))
	batchResult, err := prCreator.CreateBatchPRs(report.Repository, report.Results)
	if err != nil {
		log.Fatalf("Failed to create batch PRs: %v", err)
	}

	// Print final summary
	printFinalSummary(batchResult, report.Duration)

	log.Printf("Auto-PR completed successfully")
}

func setupLogging(level string) {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	switch strings.ToLower(level) {
	case "debug":
		log.SetOutput(os.Stdout)
	case "info", "warn", "error":
		log.SetOutput(os.Stdout)
	default:
		log.SetOutput(os.Stdout)
	}
}

func printAnalysisSummary(report *analyzer.AnalysisReport) {
	fmt.Printf("\n" + strings.Repeat("=", 60) + "\n")
	fmt.Printf("ANALYSIS SUMMARY\n")
	fmt.Printf(strings.Repeat("=", 60) + "\n")
	fmt.Printf("Repository: %s/%s\n", report.Repository.Owner, report.Repository.Name)
	fmt.Printf("Duration: %v\n", report.Duration)
	fmt.Printf("\nIssues Found:\n")
	fmt.Printf("  Total: %d\n", report.Summary.TotalIssues)
	fmt.Printf("  Critical: %d\n", report.Summary.CriticalIssues)
	fmt.Printf("  High Priority: %d\n", report.Summary.HighPriorityIssues)
	fmt.Printf("  Medium Priority: %d\n", report.Summary.MediumIssues)
	fmt.Printf("  Low Priority: %d\n", report.Summary.LowIssues)
	fmt.Printf("\nFiles Affected: %d\n", report.Summary.FilesAffected)
	fmt.Printf("PRs Recommended: %d\n", report.Summary.PRsRecommended)

	if len(report.Summary.Categories) > 0 {
		fmt.Printf("\nCategories:\n")
		for category, count := range report.Summary.Categories {
			fmt.Printf("  %s: %d\n", strings.Title(strings.ReplaceAll(category, "_", " ")), count)
		}
	}

	fmt.Printf("\nDetailed Results:\n")
	for i, result := range report.Results {
		fmt.Printf("  %d. %s - %s (Priority: %s, Issues: %d, Files: %d)\n",
			i+1,
			strings.Title(strings.ReplaceAll(result.Category, "_", " ")),
			result.Title,
			result.Priority,
			len(result.Issues),
			len(result.Files))
	}
	fmt.Printf("\n")
}

func printDryRunSummary(report *analyzer.AnalysisReport) {
	fmt.Printf("\n" + strings.Repeat("-", 60) + "\n")
	fmt.Printf("DRY RUN SUMMARY\n")
	fmt.Printf(strings.Repeat("-", 60) + "\n")
	fmt.Printf("The following PRs would be created:\n\n")

	for i, result := range report.Results {
		analyzerInstance := analyzer.NewAnalyzer(nil, nil, nil)
		title, _, _ := analyzerInstance.GeneratePRContent(result)
		fmt.Printf("PR %d: %s\n", i+1, title)
		fmt.Printf("Category: %s, Priority: %s\n", result.Category, result.Priority)
		fmt.Printf("Files to modify: %d\n", len(result.Files))
		fmt.Printf("Issues to fix: %d\n", len(result.Issues))
		if len(result.Files) > 0 {
			fmt.Printf("Files:\n")
			for file := range result.Files {
				fmt.Printf("  - %s\n", file)
			}
		}
		fmt.Printf("\n")
	}

	fmt.Printf("Run without --dry-run to create these PRs.\n")
}

func printFinalSummary(batchResult *pr.BatchPRResult, analysisDuration time.Duration) {
	fmt.Printf("\n" + strings.Repeat("=", 60) + "\n")
	fmt.Printf("FINAL SUMMARY\n")
	fmt.Printf(strings.Repeat("=", 60) + "\n")
	fmt.Printf("Repository: %s/%s\n", batchResult.Repository.Owner, batchResult.Repository.Name)
	fmt.Printf("Total Duration: %v (analysis: %v, PR creation: %v)\n",
		analysisDuration+batchResult.Duration, analysisDuration, batchResult.Duration)
	fmt.Printf("\nPR Creation Results:\n")
	fmt.Printf("  Total Attempts: %d\n", batchResult.Summary.TotalAttempts)
	fmt.Printf("  Successful: %d\n", batchResult.Summary.Successful)
	fmt.Printf("  Failed: %d\n", batchResult.Summary.Failed)
	fmt.Printf("  Skipped: %d\n", batchResult.Summary.Skipped)

	if batchResult.Summary.Successful > 0 {
		fmt.Printf("\nCreated PRs:\n")
		for _, result := range batchResult.Results {
			if result.Success && result.PR != nil {
				fmt.Printf("  • %s\n", result.PR.GetHTMLURL())
				fmt.Printf("    %s\n", result.PR.GetTitle())
			}
		}
	}

	if batchResult.Summary.Failed > 0 {
		fmt.Printf("\nFailed PRs:\n")
		for _, result := range batchResult.Results {
			if !result.Success {
				fmt.Printf("  • %s - %s: %v\n",
					result.AnalysisResult.Category,
					result.AnalysisResult.Title,
					result.Error)
			}
		}
	}

	fmt.Printf("\n")
}
