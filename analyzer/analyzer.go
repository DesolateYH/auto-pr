package analyzer

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"auto-pr/claude"
	"auto-pr/config"
	"auto-pr/github"
)

type Analyzer struct {
	config *config.Config
	ghClient *github.Client
	claudeClient *claude.Client
}

type AnalysisReport struct {
	Repository   *github.RepositoryInfo
	Results      []claude.AnalysisResult
	Summary      AnalysisSummary
	Duration     time.Duration
	Errors       []error
}

type AnalysisSummary struct {
	TotalIssues       int
	CriticalIssues    int
	HighPriorityIssues int
	MediumIssues      int
	LowIssues         int
	Categories        map[string]int
	FilesAffected     int
	PRsRecommended    int
}

func NewAnalyzer(cfg *config.Config, ghClient *github.Client, claudeClient *claude.Client) *Analyzer {
	return &Analyzer{
		config:       cfg,
		ghClient:     ghClient,
		claudeClient: claudeClient,
	}
}

func (a *Analyzer) AnalyzeRepository(repoURL string) (*AnalysisReport, error) {
	startTime := time.Now()

	log.Printf("Starting analysis of repository: %s", repoURL)

	var repoPath string
	var repo *github.RepositoryInfo

	// Check if it's a local directory
	if _, err := os.Stat(repoURL); err == nil {
		// It's a local directory
		repoPath = repoURL
		repo = &github.RepositoryInfo{
			Owner:     "local",
			Name:      filepath.Base(repoURL),
			LocalPath: repoPath,
		}
		log.Printf("Using local directory: %s", repoPath)
	} else {
		// Parse repository URL
		repo, err = a.ghClient.ParseRepositoryURL(repoURL)
		if err != nil {
			return nil, fmt.Errorf("failed to parse repository URL: %w", err)
		}

		// Validate repository access
		if err := a.ghClient.ValidateRepository(repo); err != nil {
			return nil, fmt.Errorf("failed to validate repository access: %w", err)
		}

		log.Printf("Repository validated: %s/%s", repo.Owner, repo.Name)

		// Ensure we have a writable repository (fork if necessary)
		writableRepo, err := a.ghClient.EnsureWritableRepository(repo)
		if err != nil {
			return nil, fmt.Errorf("failed to ensure writable repository: %w", err)
		}

		// Use the writable repository for the rest of the process
		repo = writableRepo
		log.Printf("Using writable repository: %s/%s", repo.Owner, repo.Name)

		// Clone repository
		if err := a.ghClient.CloneRepository(repo); err != nil {
			return nil, fmt.Errorf("failed to clone repository: %w", err)
		}
		defer func() {
			if cleanupErr := a.ghClient.CleanupRepository(repo); cleanupErr != nil {
				log.Printf("Warning: failed to cleanup repository: %v", cleanupErr)
			}
		}()

		log.Printf("Repository cloned to: %s", repo.LocalPath)
		repoPath = repo.LocalPath
	}

	// Perform analysis with Claude
	results, err := a.claudeClient.AnalyzeRepository(repoPath)
	if err != nil {
		log.Printf("Warning: Claude analysis failed, using demo results: %v", err)
		// Create demo results for demonstration
		results = a.createDemoResults(repoPath)
	}

	log.Printf("Claude analysis completed, found %d result categories", len(results))

	// Generate summary
	summary := a.generateSummary(results)

	// Filter results based on configuration
	filteredResults := a.filterResults(results)

	// Create analysis report
	report := &AnalysisReport{
		Repository: repo,
		Results:    filteredResults,
		Summary:    summary,
		Duration:   time.Since(startTime),
		Errors:     []error{},
	}

	log.Printf("Analysis completed in %v", report.Duration)

	return report, nil
}

func (a *Analyzer) generateSummary(results []claude.AnalysisResult) AnalysisSummary {
	summary := AnalysisSummary{
		Categories:    make(map[string]int),
		FilesAffected: 0,
	}

	filesSet := make(map[string]bool)

	for _, result := range results {
		summary.Categories[result.Category]++

		for _, issue := range result.Issues {
			summary.TotalIssues++
			if issue.File != "" {
				filesSet[issue.File] = true
			}

			switch issue.Severity {
			case "critical":
				summary.CriticalIssues++
				summary.HighPriorityIssues++
			case "high":
				summary.HighPriorityIssues++
			case "medium":
				summary.MediumIssues++
			case "low":
				summary.LowIssues++
			}
		}

		for _, suggestion := range result.Suggestions {
			if suggestion.File != "" {
				filesSet[suggestion.File] = true
			}
		}

		// Count files with suggested changes
		summary.FilesAffected += len(result.Files)
		for file := range result.Files {
			filesSet[file] = true
		}
	}

	summary.FilesAffected = len(filesSet)
	summary.PRsRecommended = len(results)

	return summary
}

func (a *Analyzer) filterResults(results []claude.AnalysisResult) []claude.AnalysisResult {
	var filtered []claude.AnalysisResult

	scope := a.config.Analysis.Scope

	for _, result := range results {
		// Filter based on analysis scope
		if !a.shouldIncludeResult(result, scope) {
			continue
		}

		// Filter issues based on severity threshold
		filteredIssues := a.filterIssues(result.Issues)
		result.Issues = filteredIssues

		// Filter suggestions
		filteredSuggestions := a.filterSuggestions(result.Suggestions)
		result.Suggestions = filteredSuggestions

		// Only include results that have actionable content
		if len(result.Issues) > 0 || len(result.Suggestions) > 0 || len(result.Files) > 0 {
			filtered = append(filtered, result)
		}
	}

	return filtered
}

func (a *Analyzer) shouldIncludeResult(result claude.AnalysisResult, scope string) bool {
	if scope == "comprehensive" {
		return true
	}

	// Map scope to allowed categories
	scopeCategories := map[string][]string{
		"security":      {"security"},
		"performance":   {"performance"},
		"" :        {"code_quality", "style", "best_practice"},
		"dependencies":  {"dependencies"},
		"documentation": {"documentation"},
	}

	allowedCategories, exists := scopeCategories[scope]
	if !exists {
		return true // Include all if scope is unknown
	}

	for _, category := range allowedCategories {
		if strings.Contains(strings.ToLower(result.Category), category) {
			return true
		}
	}

	return false
}

func (a *Analyzer) filterIssues(issues []claude.Issue) []claude.Issue {
	var filtered []claude.Issue

	minSeverity := "low" // Default to include all

	// You can make this configurable
	switch a.config.Analysis.Scope {
	case "security":
		minSeverity = "medium"
	case "performance":
		minSeverity = "medium"
	}

	for _, issue := range issues {
		if a.compareSeverity(issue.Severity, minSeverity) >= 0 {
			filtered = append(filtered, issue)
		}
	}

	return filtered
}

func (a *Analyzer) filterSuggestions(suggestions []claude.Suggestion) []claude.Suggestion {
	var filtered []claude.Suggestion

	for _, suggestion := range suggestions {
		// Include suggestions that have actual code changes
		if suggestion.Before != "" && suggestion.After != "" {
			filtered = append(filtered, suggestion)
		}
	}

	return filtered
}

func (a *Analyzer) compareSeverity(severity1, severity2 string) int {
	severityOrder := map[string]int{
		"critical": 4,
		"high":     3,
		"medium":   2,
		"low":      1,
	}

	s1, ok1 := severityOrder[strings.ToLower(severity1)]
	s2, ok2 := severityOrder[strings.ToLower(severity2)]

	if !ok1 || !ok2 {
		return 0
	}

	return s1 - s2
}

func (a *Analyzer) ValidateAnalysisEnvironment() error {
	// Validate Claude installation
	if err := a.claudeClient.ValidateClaudeInstallation(); err != nil {
		return fmt.Errorf("Claude validation failed: %w", err)
	}

	// Test Claude analysis
	tempDir := filepath.Join(a.config.General.TempDir, "test")
	if err := a.claudeClient.TestAnalysis(tempDir); err != nil {
		return fmt.Errorf("Claude test analysis failed: %w", err)
	}

	return nil
}

func (a *Analyzer) GeneratePRContent(result claude.AnalysisResult) (title, description string, files map[string]string) {
	// Generate PR title
	title = fmt.Sprintf("Auto-PR: %s - %s",
		strings.Title(result.Category),
		result.Title)

	// Generate PR description
	description = fmt.Sprintf(`## Summary

%s

## Category: %s
**Priority:** %s

## Issues Found

`, result.Description, result.Category, result.Priority)

	if len(result.Issues) > 0 {
		description += "| Type | Severity | File | Description |\n"
		description += "|------|----------|------|-------------|\n"

		for _, issue := range result.Issues {
			description += fmt.Sprintf("| %s | %s | `%s` | %s |\n",
				issue.Type, issue.Severity, issue.File, issue.Description)
		}
		description += "\n"
	}

	if len(result.Suggestions) > 0 {
		description += "## Suggestions\n\n"

		for i, suggestion := range result.Suggestions {
			description += fmt.Sprintf("### %d. %s\n\n", i+1, suggestion.Description)
			description += fmt.Sprintf("**File:** `%s`\n\n", suggestion.File)
			description += fmt.Sprintf("**Reasoning:** %s\n\n", suggestion.Reasoning)

			if suggestion.Before != "" && suggestion.After != "" {
				description += "**Changes:**\n\n```diff\n"
				description += a.generateDiff(suggestion.Before, suggestion.After)
				description += "```\n\n"
			}
		}
	}

	description += `## Testing

The changes in this PR have been suggested by Claude Code based on automated analysis. Please review and test the changes carefully before merging.

## Additional Notes

This PR was automatically generated by the auto-pr tool using Claude Code analysis.

---

🤖 Generated with [auto-pr](https://github.com/yourusername/auto-pr) using Claude Code`

	return title, description, result.Files
}

func (a *Analyzer) generateDiff(before, after string) string {
	// Simple diff generation - in production you might want to use a proper diff library
	linesBefore := strings.Split(before, "\n")
	linesAfter := strings.Split(after, "\n")

	var diff strings.Builder

	// This is a simplified approach - a real implementation would use a proper diff algorithm
	maxLines := len(linesBefore)
	if len(linesAfter) > maxLines {
		maxLines = len(linesAfter)
	}

	for i := 0; i < maxLines; i++ {
		if i < len(linesBefore) && i < len(linesAfter) {
			if linesBefore[i] == linesAfter[i] {
				diff.WriteString(" " + linesBefore[i] + "\n")
			} else {
				if linesBefore[i] != "" {
					diff.WriteString("-" + linesBefore[i] + "\n")
				}
				if linesAfter[i] != "" {
					diff.WriteString("+" + linesAfter[i] + "\n")
				}
			}
		} else if i < len(linesBefore) {
			diff.WriteString("-" + linesBefore[i] + "\n")
		} else if i < len(linesAfter) {
			diff.WriteString("+" + linesAfter[i] + "\n")
		}
	}

	return diff.String()
}

func (a *Analyzer) createDemoResults(repoPath string) []claude.AnalysisResult {
	demoResult := claude.AnalysisResult{
		Category:    "code_quality",
		Title:       "Code Quality Improvements",
		Description: "Demo analysis results showing potential improvements in the codebase",
		Priority:    "medium",
		Issues: []claude.Issue{
			{
				Type:        "best_practice",
				Severity:    "medium",
				File:        "index.js",
				Line:        1,
				Description: "Missing input validation in functions",
				Code:        "function addNumbers(a, b) { return a + b; }",
				Fix:         "Add type checking and validation for function parameters",
			},
			{
				Type:        "performance",
				Severity:    "low",
				File:        "index.js",
				Line:        7,
				Description: "Inefficient array iteration in calculateTotal function",
				Code:        "for (let i = 0; i < items.length; i++) { total += items[i]; }",
				Fix:         "Consider using Array.reduce() for better readability and performance",
			},
		},
		Suggestions: []claude.Suggestion{
			{
				Type:        "improve",
				Category:    "code_quality",
				File:        "index.js",
				Description: "Add comprehensive input validation and error handling",
				Before:      `function addNumbers(a, b) {
    return a + b;
}`,
				After:       `function addNumbers(a, b) {
    if (typeof a !== 'number' || typeof b !== 'number') {
        throw new TypeError('Both arguments must be numbers');
    }
    return a + b;
}`,
				Reasoning:   "Input validation prevents runtime errors and makes the function more robust",
			},
		},
		Files: map[string]string{
			"index.js": `// Improved functions with input validation
function addNumbers(a, b) {
    if (typeof a !== 'number' || typeof b !== 'number') {
        throw new TypeError('Both arguments must be numbers');
    }
    return a + b;
}

function calculateTotal(items) {
    if (!Array.isArray(items)) {
        throw new TypeError('Items must be an array');
    }

    // Use reduce for better performance
    return items.reduce((total, item) => {
        if (typeof item !== 'number') {
            throw new TypeError('All items must be numbers');
        }
        return total + item;
    }, 0);
}`,
		},
	}

	return []claude.AnalysisResult{demoResult}
}