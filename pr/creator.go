package pr

import (
	"fmt"
	"log"
	"strings"
	"time"

	"auto-pr/claude"
	"auto-pr/config"
	gh "auto-pr/github"
	"github.com/google/go-github/v56/github"
)

type PRCreator struct {
	config   *config.Config
	ghClient *gh.Client
}

type PRCreationResult struct {
	PR             *github.PullRequest
	AnalysisResult claude.AnalysisResult
	Success        bool
	Error          error
	Duration       time.Duration
}

type BatchPRResult struct {
	Repository *gh.RepositoryInfo
	Results    []PRCreationResult
	Summary    PRSummary
	Duration   time.Duration
}

type PRSummary struct {
	TotalAttempts int
	Successful    int
	Failed        int
	Skipped       int
}

func NewPRCreator(cfg *config.Config, ghClient *gh.Client) *PRCreator {
	return &PRCreator{
		config:   cfg,
		ghClient: ghClient,
	}
}

func (p *PRCreator) CreatePR(repo *gh.RepositoryInfo, result claude.AnalysisResult) (*PRCreationResult, error) {
	startTime := time.Now()

	log.Printf("Creating PR for %s: %s", result.Category, result.Title)

	// Generate PR content
	title, description, files := p.generatePRContent(result)

	// Validate files
	if len(files) == 0 {
		return &PRCreationResult{
			AnalysisResult: result,
			Success:        false,
			Error:          fmt.Errorf("no files to modify for this analysis result"),
			Duration:       time.Since(startTime),
		}, nil
	}

	// Generate branch name
	branchName := p.generateBranchName(result)

	// Create PR request
	prRequest := &gh.PullRequest{
		Title:       title,
		Description: description,
		BranchName:  branchName,
		Files:       files,
		IsDraft:     p.config.PR.CreateDrafts,
	}

	// Create the PR - use different method based on whether repo is a fork
	var pullRequest *github.PullRequest
	var err error

	if repo.IsFork {
		// Create PR from fork to original repository
		log.Printf("Creating PR from fork %s/%s to original repository %s/%s",
			repo.Owner, repo.Name, repo.OriginalOwner, repo.Name)
		pullRequest, err = p.ghClient.CreatePullRequestFromFork(repo, prRequest.Title, prRequest.Description, prRequest.BranchName)
	} else {
		// Create PR in the same repository using the existing method
		log.Printf("Creating PR in repository %s/%s", repo.Owner, repo.Name)
		pullRequest, err = p.ghClient.CreatePullRequest(repo, prRequest)
	}

	if err != nil {
		return &PRCreationResult{
			AnalysisResult: result,
			Success:        false,
			Error:          fmt.Errorf("failed to create pull request: %w", err),
			Duration:       time.Since(startTime),
		}, nil
	}

	log.Printf("Successfully created PR: %s", pullRequest.GetHTMLURL())

	return &PRCreationResult{
		PR:             pullRequest,
		AnalysisResult: result,
		Success:        true,
		Duration:       time.Since(startTime),
	}, nil
}

func (p *PRCreator) CreateBatchPRs(repo *gh.RepositoryInfo, results []claude.AnalysisResult) (*BatchPRResult, error) {
	startTime := time.Now()

	log.Printf("Creating batch PRs for %d analysis results", len(results))

	batchResult := &BatchPRResult{
		Repository: repo,
		Results:    []PRCreationResult{},
		Summary: PRSummary{
			TotalAttempts: len(results),
		},
	}

	for _, result := range results {
		// Check if we should create a PR for this result
		if !p.shouldCreatePR(result) {
			log.Printf("Skipping PR creation for %s: %s", result.Category, result.Title)
			batchResult.Summary.Skipped++
			continue
		}

		// Create PR
		result, err := p.CreatePR(repo, result)
		if err != nil {
			log.Printf("Failed to create PR for %s: %v", result.AnalysisResult.Category, err)
			batchResult.Summary.Failed++
		} else {
			batchResult.Results = append(batchResult.Results, *result)
			if result.Success {
				batchResult.Summary.Successful++
			} else {
				batchResult.Summary.Failed++
			}
		}

		// Add delay between PR creations to avoid rate limiting
		time.Sleep(1 * time.Second)
	}

	batchResult.Duration = time.Since(startTime)

	log.Printf("Batch PR creation completed: %d successful, %d failed, %d skipped in %v",
		batchResult.Summary.Successful,
		batchResult.Summary.Failed,
		batchResult.Summary.Skipped,
		batchResult.Duration)

	return batchResult, nil
}

func (p *PRCreator) generatePRContent(result claude.AnalysisResult) (title, description string, files map[string]string) {
	// Use template from config if available
	if p.config.PR.PRTitleTemplate != "" {
		title = p.applyTemplate(p.config.PR.PRTitleTemplate, result)
	} else {
		title = fmt.Sprintf("Auto-PR: %s - %s",
			strings.Title(strings.ReplaceAll(result.Category, "_", " ")),
			result.Title)
	}

	if p.config.PR.PRBodyTemplate != "" {
		description = p.applyTemplate(p.config.PR.PRBodyTemplate, result)
	} else {
		description = p.generateDefaultDescription(result)
	}

	// If no files to modify but we have suggestions or issues, create a documentation file
	files = result.Files
	if len(files) == 0 && (len(result.Suggestions) > 0 || len(result.Issues) > 0) {
		files = p.generateDocumentationFiles(result)
		log.Printf("📝 Generated %d documentation files for PR", len(files))
	}

	return title, description, files
}

func (p *PRCreator) applyTemplate(template string, result claude.AnalysisResult) string {
	// Simple template replacement - in production you might want to use a proper template engine
	replacements := map[string]string{
		"{{.Category}}":    strings.Title(strings.ReplaceAll(result.Category, "_", " ")),
		"{{.Title}}":       result.Title,
		"{{.Description}}": result.Description,
		"{{.Priority}}":    result.Priority,
		"{{.IssuesCount}}": fmt.Sprintf("%d", len(result.Issues)),
	}

	content := template
	for placeholder, value := range replacements {
		content = strings.ReplaceAll(content, placeholder, value)
	}

	return content
}

func (p *PRCreator) generateDefaultDescription(result claude.AnalysisResult) string {
	var description strings.Builder

	description.WriteString("## Summary\n\n")
	description.WriteString(result.Description)
	description.WriteString(fmt.Sprintf("\n\n**Category:** %s  \n", result.Category))
	description.WriteString(fmt.Sprintf("**Priority:** %s\n\n", result.Priority))

	if len(result.Issues) > 0 {
		description.WriteString("## Issues Found\n\n")
		description.WriteString("| Type | Severity | File | Line | Description |\n")
		description.WriteString("|------|----------|------|------|-------------|\n")

		for _, issue := range result.Issues {
			lineStr := ""
			if issue.Line > 0 {
				lineStr = fmt.Sprintf("%d", issue.Line)
			}
			description.WriteString(fmt.Sprintf("| %s | %s | `%s` | %s | %s |\n",
				issue.Type, issue.Severity, issue.File, lineStr, issue.Description))
		}
		description.WriteString("\n")
	}

	if len(result.Suggestions) > 0 {
		description.WriteString("## Suggestions\n\n")

		for i, suggestion := range result.Suggestions {
			description.WriteString(fmt.Sprintf("### %d. %s\n\n", i+1, suggestion.Description))
			description.WriteString(fmt.Sprintf("**File:** `%s`\n", suggestion.File))
			description.WriteString(fmt.Sprintf("**Type:** %s\n", suggestion.Type))
			description.WriteString(fmt.Sprintf("**Category:** %s\n\n", suggestion.Category))

			if suggestion.Reasoning != "" {
				description.WriteString(fmt.Sprintf("**Reasoning:** %s\n\n", suggestion.Reasoning))
			}

			if suggestion.Before != "" && suggestion.After != "" {
				description.WriteString("**Changes:**\n\n```diff\n")
				description.WriteString(p.generateSimpleDiff(suggestion.Before, suggestion.After))
				description.WriteString("```\n\n")
			}
		}
	}

	if len(result.Files) > 0 {
		description.WriteString("## Files Modified\n\n")
		for file := range result.Files {
			description.WriteString(fmt.Sprintf("- `%s`\n", file))
		}
		description.WriteString("\n")
	}

	description.WriteString(`## Testing

Please review and test these changes carefully before merging. The automated analysis provides suggestions, but human review is essential for ensuring the changes are appropriate and don't introduce new issues.

## Verification

- [ ] Code changes have been reviewed
- [ ] Tests pass (if applicable)
- [ ] No new security vulnerabilities introduced
- [ ] Performance impact has been assessed
- [ ] Documentation updated (if needed)

## Additional Information

This pull request was automatically generated by the auto-pr tool using Claude Code analysis. The analysis identified potential improvements and issues in the codebase.

---

🤖 Generated with [auto-pr](https://github.com/yourusername/auto-pr) using Claude Code`)

	return description.String()
}

func (p *PRCreator) generateBranchName(result claude.AnalysisResult) string {
	// Generate a safe branch name based on category and title
	prefix := p.config.PR.BranchPrefix
	if prefix == "" {
		prefix = "auto-pr"
	}
	// Remove any trailing slash from prefix for consistency
	prefix = strings.TrimSuffix(prefix, "/")

	// Clean and truncate title for branch name
	title := strings.ToLower(result.Title)
	title = strings.ReplaceAll(title, " ", "-")
	title = strings.ReplaceAll(title, "_", "-")

	// Remove special characters
	safeTitle := ""
	for _, r := range title {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			safeTitle += string(r)
		}
	}

	// Limit length further for GitHub API compatibility
	if len(safeTitle) > 20 {
		safeTitle = safeTitle[:20]
	}

	// Add timestamp to avoid conflicts
	timestamp := time.Now().Format("20060102-150405")

	// Extremely simple branch name format for GitHub API compatibility
	branchName := fmt.Sprintf("pr-%s-%s", result.Category, timestamp)

	// Alternative: try different formats if needed
	// branchName := fmt.Sprintf("fix-%s", timestamp)
	// branchName := fmt.Sprintf("update-%s", timestamp)

	// Ensure branch name is valid for Git and GitHub API
	branchName = strings.ReplaceAll(branchName, "--", "-")
	branchName = strings.Trim(branchName, "-")

	// Final validation: ensure no slashes in branch name for GitHub API compatibility
	branchName = strings.ReplaceAll(branchName, "/", "-")

	return branchName
}

func (p *PRCreator) shouldCreatePR(result claude.AnalysisResult) bool {
	// Don't create PR if there are no issues or suggestions
	if len(result.Issues) == 0 && len(result.Suggestions) == 0 {
		log.Printf("Skipping PR: no issues or suggestions to address")
		return false
	}

	// Log what type of content we have
	if len(result.Files) > 0 {
		log.Printf("✅ PR eligible: %d files to modify", len(result.Files))
	} else if len(result.Suggestions) > 0 {
		log.Printf("✅ PR eligible: %d suggestions (will create documentation PR)", len(result.Suggestions))
	} else if len(result.Issues) > 0 {
		log.Printf("✅ PR eligible: %d issues (will create issue documentation PR)", len(result.Issues))
	}

	// Skip low priority issues if configured
	if result.Priority == "low" && p.config.Analysis.Scope != "comprehensive" {
		log.Printf("Skipping PR: low priority issue")
		return false
	}

	return true
}

func (p *PRCreator) generateSimpleDiff(before, after string) string {
	// Very simple diff generation for demonstration
	beforeLines := strings.Split(before, "\n")
	afterLines := strings.Split(after, "\n")

	var diff strings.Builder

	// Find common prefix and suffix
	commonPrefix := 0
	minLen := len(beforeLines)
	if len(afterLines) < minLen {
		minLen = len(afterLines)
	}

	for i := 0; i < minLen; i++ {
		if beforeLines[i] == afterLines[i] {
			commonPrefix++
		} else {
			break
		}
	}

	// Find common suffix
	commonSuffix := 0
	for i := 1; i <= minLen-commonPrefix; i++ {
		if beforeLines[len(beforeLines)-i] == afterLines[len(afterLines)-i] {
			commonSuffix++
		} else {
			break
		}
	}

	// Generate diff for the changed part
	for i := commonPrefix; i < len(beforeLines)-commonSuffix; i++ {
		diff.WriteString("-" + beforeLines[i] + "\n")
	}

	for i := commonPrefix; i < len(afterLines)-commonSuffix; i++ {
		diff.WriteString("+" + afterLines[i] + "\n")
	}

	return diff.String()
}

func (p *PRCreator) ValidatePRCreation(result claude.AnalysisResult) error {
	// Validate that the result is suitable for PR creation
	if result.Title == "" {
		return fmt.Errorf("result title cannot be empty")
	}

	if result.Category == "" {
		return fmt.Errorf("result category cannot be empty")
	}

	if len(result.Files) == 0 {
		return fmt.Errorf("no files specified for modification")
	}

	// Validate file paths
	for filePath := range result.Files {
		if filePath == "" {
			return fmt.Errorf("empty file path in result files")
		}

		// Check for suspicious file paths
		if strings.Contains(filePath, "..") {
			return fmt.Errorf("suspicious file path: %s", filePath)
		}
	}

	return nil
}

// GenerateDocumentationFiles creates documentation files for issues and suggestions when no code changes are available
func (p *PRCreator) GenerateDocumentationFiles(result claude.AnalysisResult) map[string]string {
	return p.generateDocumentationFiles(result)
}

// generateDocumentationFiles creates documentation files for issues and suggestions when no code changes are available
func (p *PRCreator) generateDocumentationFiles(result claude.AnalysisResult) map[string]string {
	files := make(map[string]string)

	// Create a markdown file with detailed analysis and recommendations
	var doc strings.Builder

	// Header
	doc.WriteString("# " + result.Title + "\n\n")
	doc.WriteString("**Category:** " + result.Category + "\n")
	doc.WriteString("**Priority:** " + result.Priority + "\n\n")

	// Description
	doc.WriteString("## Description\n\n")
	doc.WriteString(result.Description + "\n\n")

	// Issues section
	if len(result.Issues) > 0 {
		doc.WriteString("## Issues Found\n\n")
		for i, issue := range result.Issues {
			doc.WriteString(fmt.Sprintf("### %d. %s\n\n", i+1, issue.Description))
			doc.WriteString(fmt.Sprintf("- **Type:** %s\n", issue.Type))
			doc.WriteString(fmt.Sprintf("- **Severity:** %s\n", issue.Severity))
			if issue.File != "" {
				doc.WriteString(fmt.Sprintf("- **File:** `%s`\n", issue.File))
				if issue.Line > 0 {
					doc.WriteString(fmt.Sprintf("- **Line:** %d\n", issue.Line))
				}
			}
			if issue.Code != "" {
				doc.WriteString("\n**Problematic Code:**\n```")
				doc.WriteString(issue.Code)
				doc.WriteString("```\n\n")
			}
			if issue.Fix != "" {
				doc.WriteString("**Suggested Fix:**\n```\n")
				doc.WriteString(issue.Fix)
				doc.WriteString("\n```\n\n")
			}
		}
	}

	// Suggestions section
	if len(result.Suggestions) > 0 {
		doc.WriteString("## Recommendations\n\n")
		for i, suggestion := range result.Suggestions {
			doc.WriteString(fmt.Sprintf("### %d. %s\n\n", i+1, suggestion.Description))
			doc.WriteString(fmt.Sprintf("- **Type:** %s\n", suggestion.Type))
			doc.WriteString(fmt.Sprintf("- **Category:** %s\n", suggestion.Category))
			if suggestion.File != "" {
				doc.WriteString(fmt.Sprintf("- **File:** `%s`\n", suggestion.File))
			}
			if suggestion.Reasoning != "" {
				doc.WriteString("\n**Reasoning:**\n")
				doc.WriteString(suggestion.Reasoning)
				doc.WriteString("\n\n")
			}
			if suggestion.Before != "" && suggestion.After != "" {
				doc.WriteString("**Code Changes:**\n```diff\n")
				doc.WriteString(p.generateSimpleDiff(suggestion.Before, suggestion.After))
				doc.WriteString("```\n\n")
			}
		}
	}

	// Next steps
	doc.WriteString("## Next Steps\n\n")
	doc.WriteString("1. Review the issues and suggestions above\n")
	doc.WriteString("2. Implement the recommended fixes\n")
	doc.WriteString("3. Test the changes thoroughly\n")
	doc.WriteString("4. Update relevant documentation\n\n")

	// Footer
	doc.WriteString("---\n\n")
	doc.WriteString("*This analysis was automatically generated by auto-pr using Claude Code*\n")

	// Create the documentation file
	filename := fmt.Sprintf("AUTO_PR_ANALYSIS_%s.md", strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(result.Category, " ", "_"), "/", "_")))
	files[filename] = doc.String()

	return files
}
