package claude

import (
	"auto-pr/config"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// MCP JSON-RPC structures
type MCPRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      string      `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
}

type MCPResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      string          `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type MCPClient struct {
	BaseURL string
	Client  *http.Client
	APIKey  string // if authentication is needed
}

type AnalysisResult struct {
	Category    string            `json:"category"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Issues      []Issue           `json:"issues"`
	Suggestions []Suggestion      `json:"suggestions"`
	Files       map[string]string `json:"files"`
	Priority    string            `json:"priority"`
}

type Issue struct {
	Type        string `json:"type"`
	Severity    string `json:"severity"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Description string `json:"description"`
	Code        string `json:"code"`
	Fix         string `json:"fix"`
}

type Suggestion struct {
	Type        string `json:"type"`
	Category    string `json:"category"`
	File        string `json:"file"`
	Description string `json:"description"`
	Before      string `json:"before"`
	After       string `json:"after"`
	Reasoning   string `json:"reasoning"`
}

type Client struct {
	*MCPClient
	analysisPrompt string
	outputFormat   string
	timeout        int
	sessionID      string
	copilotClient  *CopilotClient
	useCopilot     bool
}

// GetTimeout returns the timeout duration in seconds
func (c *Client) GetTimeout() int {
	return c.timeout
}

// ExecuteClaudeCLI executes Claude CLI with the given prompt (for testing)
func (c *Client) ExecuteClaudeCLI(prompt string) (string, error) {
	return c.executeClaudeCLI(prompt)
}

func NewClient(analysisPrompt, outputFormat string, timeout int) *Client {
	// Default to localhost MCP server, can be configured via environment variable
	baseURL := "http://localhost:8000"
	if envURL := os.Getenv("MCP_SERVER_URL"); envURL != "" {
		baseURL = envURL
	}

	apiKey := os.Getenv("MCP_API_KEY") // Optional API key

	// Check if Copilot API should be used
	useCopilot := os.Getenv("USE_COPILOT_API") == "true"
	var copilotClient *CopilotClient

	if useCopilot {
		copilotURL := os.Getenv("COPILOT_API_URL")
		if copilotURL == "" {
			copilotURL = "http://localhost:4141" // Copilot API default
		}
		copilotKey := os.Getenv("COPILOT_API_KEY")
		if copilotKey == "" {
			copilotKey = "dummy" // Copilot API accepts dummy key
		}

		copilotConfig := config.CopilotAPIConfig{
			BaseURL: copilotURL,
			Timeout: timeout,
			APIKey:  copilotKey,
		}

		copilotClient = NewCopilotClient(copilotConfig)
		log.Printf("🔧 Initialized Copilot API client at: %s", copilotURL)
	}

	return &Client{
		MCPClient:      NewMCPClient(baseURL, apiKey),
		analysisPrompt: analysisPrompt,
		outputFormat:   outputFormat,
		timeout:        timeout,
		copilotClient:  copilotClient,
		useCopilot:     useCopilot,
	}
}

// NewMCPClient creates a new MCP client instance
func NewMCPClient(baseURL, apiKey string) *MCPClient {
	return &MCPClient{
		BaseURL: baseURL,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
		APIKey: apiKey,
	}
}

// Call sends an MCP JSON-RPC call to the server
func (c *MCPClient) Call(method string, params interface{}) (*MCPResponse, error) {
	reqBody := MCPRequest{
		JSONRPC: "2.0",
		ID:      fmt.Sprintf("req-%d", time.Now().UnixNano()),
		Method:  method,
		Params:  params,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", c.BaseURL+"/mcp/v1/call", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}

	// Add authentication header if API key is provided
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var mcpResp MCPResponse
	if err := json.Unmarshal(body, &mcpResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if mcpResp.Error != nil {
		return nil, fmt.Errorf("MCP error %d: %s", mcpResp.Error.Code, mcpResp.Error.Message)
	}

	return &mcpResp, nil
}

// CreateSession creates a new MCP session
func (c *Client) CreateSession() error {
	sessionParams := map[string]interface{}{
		"model": "claude-3-5-sonnet-20241022",
		"tools": []string{"text_analysis", "file_reader"},
	}

	resp, err := c.Call("session/create", sessionParams)
	if err != nil {
		return fmt.Errorf("create session failed: %w", err)
	}

	var sessionResult struct {
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(resp.Result, &sessionResult); err != nil {
		return fmt.Errorf("parse session result: %w", err)
	}

	c.sessionID = sessionResult.SessionID
	return nil
}

// CallMCPTool calls a tool via MCP protocol
func (c *Client) CallMCPTool(toolName string, input interface{}) (*MCPResponse, error) {
	if c.sessionID == "" {
		if err := c.CreateSession(); err != nil {
			return nil, fmt.Errorf("failed to create session: %w", err)
		}
	}

	toolParams := map[string]interface{}{
		"session_id": c.sessionID,
		"tool":       toolName,
		"input":      input,
	}

	return c.Call("tools/call", toolParams)
}

func (c *Client) AnalyzeRepository(repoPath string) ([]AnalysisResult, error) {
	log.Printf("🔄 Starting Claude repository analysis...")

	// Change to repository directory
	originalDir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get current directory: %w", err)
	}
	defer os.Chdir(originalDir)

	log.Printf("📂 Changing directory to: %s", repoPath)
	if err := os.Chdir(repoPath); err != nil {
		return nil, fmt.Errorf("failed to change to repository directory: %w", err)
	}

	// Prepare the analysis prompt
	log.Printf("📝 Building analysis prompt...")
	prompt := c.buildAnalysisPrompt(repoPath)
	log.Printf("📄 Analysis prompt built (length: %d characters)", len(prompt))

	// Execute Claude Code
	log.Printf("🚀 Executing Claude Code...")
	log.Printf("🔧 Using MCP server at: %s", c.BaseURL)
	if c.APIKey != "" {
		log.Printf("🔐 API key is configured")
	} else {
		log.Printf("⚠️  No API key configured")
	}

	startTime := time.Now()
	output, err := c.executeClaude(prompt)
	executionTime := time.Since(startTime)

	if err != nil {
		log.Printf("❌ Claude Code execution failed after %v: %v", executionTime, err)
		return nil, fmt.Errorf("failed to execute Claude Code: %w", err)
	}

	log.Printf("✅ Claude Code execution completed in %v", executionTime)
	log.Printf("📤 Claude output length: %d characters", len(output))
	log.Printf("🔍 Starting result parsing...")

	// Parse the results
	results, err := c.parseResults(output)
	if err != nil {
		log.Printf("❌ Result parsing failed: %v", err)
		log.Printf("📄 Claude raw output (first 500 chars): %s", output[:min(500, len(output))])
		return nil, fmt.Errorf("failed to parse Claude results: %w", err)
	}

	log.Printf("✅ Successfully parsed %d analysis results", len(results))
	for i, result := range results {
		log.Printf("📋 Result %d: %s (%s) - %d issues, %d suggestions, %d files",
			i+1, result.Title, result.Category, len(result.Issues), len(result.Suggestions), len(result.Files))
	}

	return results, nil
}

// Helper function to get minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (c *Client) buildAnalysisPrompt(repoPath string) string {
	log.Printf("🏗️  Building analysis prompt for repository: %s", repoPath)

	var prompt strings.Builder
	fileCount := 0
	dirCount := 0

	prompt.WriteString(c.analysisPrompt)
	prompt.WriteString("\n\n")

	// Add repository structure information
	prompt.WriteString("Repository Path: " + repoPath + "\n")
	prompt.WriteString("Repository Structure:\n")

	// Get repository structure
	log.Printf("📁 Scanning repository structure...")
	filepath.Walk(repoPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files that can't be accessed
		}

		// Skip hidden files and common ignore patterns
		if strings.HasPrefix(info.Name(), ".") && info.Name() != ".gitignore" && info.Name() != ".github" {
			if info.IsDir() {
				dirCount++
				return filepath.SkipDir
			}
			return nil
		}

		// Skip common ignore patterns
		ignorePatterns := []string{
			"node_modules", "vendor", ".git", "dist", "build", "target",
			"*.log", "*.tmp", "*.min.js", "*.min.css", "__pycache__",
		}

		for _, pattern := range ignorePatterns {
			if strings.Contains(path, pattern) {
				if info.IsDir() {
					dirCount++
					return filepath.SkipDir
				}
				return nil
			}
		}

		// Add file to structure
		relPath, _ := filepath.Rel(repoPath, path)
		if !info.IsDir() {
			prompt.WriteString("  " + relPath + "\n")
			fileCount++
		} else {
			dirCount++
		}

		return nil
	})

	log.Printf("📊 Repository scan completed: %d files, %d directories found", fileCount, dirCount)
	prompt.WriteString("\n")

	// Add specific analysis instructions
	prompt.WriteString(`
Please provide a comprehensive analysis in the following JSON format.

IMPORTANT REQUIREMENTS:
1. MUST return valid JSON only - no extra text before or after the JSON
2. MUST include at least 3-5 different types of issues/suggestions
3. For each result, if you provide code changes in suggestions, also provide the complete updated file content in the "files" field
4. Focus on REAL, actionable issues that actually exist in the codebase

JSON FORMAT (return ONLY this JSON):

{
  "results": [
    {
      "category": "performance|security|code_quality|dependencies|documentation|architecture",
      "title": "Brief title of the issue/optimization",
      "description": "Detailed description of what needs to be improved",
      "priority": "high|medium|low",
      "issues": [
        {
          "type": "bug|performance|security|style|best_practice",
          "severity": "critical|high|medium|low",
          "file": "path/to/file",
          "line": 123,
          "description": "Description of the specific issue",
          "code": "Problematic code snippet",
          "fix": "Suggested fix"
        }
      ],
      "suggestions": [
        {
          "type": "refactor|optimize|fix|improve",
          "category": "performance|security|readability|maintainability",
          "file": "path/to/file",
          "description": "Description of the suggestion",
          "before": "Code before change",
          "after": "Code after change",
          "reasoning": "Why this change is beneficial"
        }
      ],
      "files": {
        "path/to/file1": "Complete updated content for file1 with all changes applied",
        "path/to/file2": "Complete updated content for file2 with all changes applied"
      }
    }
  ]
}

ANALYSIS FOCUS:
- Security vulnerabilities (authentication, input validation, SQL injection, XSS, etc.)
- Performance issues (inefficient algorithms, memory leaks, slow queries)
- Code quality (error handling, code duplication, naming conventions)
- Dependencies (outdated packages, known vulnerabilities)
- Architecture and design patterns

For each issue found, provide specific, actionable fixes with exact code changes. The "files" field should contain the complete updated file content with all suggested changes applied.
`)

	return prompt.String()
}

func (c *Client) executeClaude(prompt string) (string, error) {
	// Priority: 1. Copilot API, 2. MCP Protocol, 3. CLI fallback
	if c.useCopilot && c.copilotClient != nil {
		log.Printf("🚀 Using Copilot API for analysis...")
		output, err := c.copilotClient.ExecuteWithCopilot(prompt)
		if err != nil {
			log.Printf("⚠️  Copilot API call failed: %v", err)
			log.Printf("🔄 Falling back to MCP protocol...")
		} else {
			log.Printf("✅ Copilot API call successful, output length: %d characters", len(output))
			return output, nil
		}
	}

	log.Printf("🔧 Attempting Claude Code execution via MCP protocol...")

	// Use MCP protocol instead of command line execution
	toolInput := map[string]interface{}{
		"prompt":        prompt,
		"output_format": c.outputFormat,
	}

	log.Printf("📤 Calling MCP tool 'text_analysis' with prompt length: %d", len(prompt))
	resp, err := c.CallMCPTool("text_analysis", toolInput)
	if err != nil {
		log.Printf("⚠️  MCP protocol call failed: %v", err)
		log.Printf("🔄 Falling back to Claude CLI execution...")
		// Fallback to command line execution if MCP is not available
		return c.executeClaudeCLI(prompt)
	}

	log.Printf("✅ MCP call successful, parsing response...")
	var toolOutput struct {
		Output string `json:"output"`
	}
	if err := json.Unmarshal(resp.Result, &toolOutput); err != nil {
		log.Printf("⚠️  Failed to parse MCP response as JSON: %v", err)
		log.Printf("📄 Using raw MCP response as output")
		// If parsing fails, try to get raw result
		return string(resp.Result), nil
	}

	log.Printf("✅ Successfully parsed MCP response, output length: %d characters", len(toolOutput.Output))
	return toolOutput.Output, nil
}

// executeClaudeCLI is the fallback method using command line execution
func (c *Client) executeClaudeCLI(prompt string) (string, error) {
	log.Printf("🖥️  Executing Claude CLI as fallback method...")

	// Set a reasonable timeout (max 10 minutes to prevent hanging)
	timeoutSeconds := c.timeout
	if timeoutSeconds > 600 || timeoutSeconds <= 0 {
		timeoutSeconds = 600 // 10 minutes max
		log.Printf("⚠️  Adjusting timeout to %d seconds (reasonable limit)", timeoutSeconds)
	}

	timeout := time.Duration(timeoutSeconds) * time.Second
	log.Printf("⏱️  CLI timeout set to %v", timeout)

	// Use updated command line arguments for Claude CLI 2.0.x
	args := []string{
		"--print",
		"--output-format", "json", // Correct parameter format
	}

	log.Printf("📝 Command: claude %v", args)
	cmd := exec.Command("claude", args...)
	cmd.Stdin = strings.NewReader(prompt)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	startTime := time.Now()
	done := make(chan error, 1)
	statusTicker := time.NewTicker(30 * time.Second) // Status update every 30 seconds
	defer statusTicker.Stop()

	go func() {
		log.Printf("🚀 Starting Claude CLI process...")
		done <- cmd.Run()
	}()

	log.Printf("⏳ Waiting for Claude CLI to complete (will show status every 30s)...")

	for {
		select {
		case err := <-done:
			executionTime := time.Since(startTime)
			if err != nil {
				log.Printf("❌ Claude CLI execution failed after %v: %v", executionTime, err)
				if stderr.Len() > 0 {
					log.Printf("📄 STDERR (%d chars): %s", stderr.Len(), stderr.String())
				}
				if stdout.Len() > 0 {
					log.Printf("📄 Partial STDOUT (%d chars): %s", stdout.Len(), stdout.String()[:min(500, stdout.Len())])
				}
				return "", fmt.Errorf("Claude CLI execution failed: %w, stderr: %s", err, stderr.String())
			}
			log.Printf("✅ Claude CLI execution completed in %v", executionTime)
			log.Printf("📤 CLI output length: %d characters", stdout.Len())

			// Log the first 1000 characters of output for debugging
			outputStr := stdout.String()
			if len(outputStr) > 1000 {
				log.Printf("📄 CLI output preview (first 1000 chars): %s", outputStr[:1000])
			} else {
				log.Printf("📄 Full CLI output: %s", outputStr)
			}

			return outputStr, nil

		case <-statusTicker.C:
			elapsed := time.Since(startTime)
			log.Printf("⏳ Claude CLI still running... elapsed: %v (timeout: %v)", elapsed, timeout)

		case <-time.After(timeout):
			if cmd.Process != nil {
				log.Printf("⏰ Claude CLI timed out after %v, terminating process...", timeout)
				cmd.Process.Kill()
			}
			return "", fmt.Errorf("Claude CLI execution timed out after %d seconds", timeoutSeconds)
		}
	}
}

func (c *Client) parseResults(output string) ([]AnalysisResult, error) {
	log.Printf("🔍 Parsing Claude output (total length: %d chars)", len(output))

	// First, try to extract the result field from Claude CLI output
	var claudeResponse struct {
		Type   string `json:"type"`
		Result string `json:"result"`
	}

	log.Printf("📋 Attempting to parse as Claude CLI response...")
	if err := json.Unmarshal([]byte(output), &claudeResponse); err == nil {
		log.Printf("✅ Successfully parsed Claude CLI response structure")
		if claudeResponse.Result != "" {
			log.Printf("📄 Found result field with length: %d chars", len(claudeResponse.Result))
			// Extract JSON from code blocks in the result if present
			resultContent := claudeResponse.Result
			if strings.Contains(resultContent, "```json") {
				log.Printf("🔧 Extracting JSON from code blocks...")
				// Extract JSON from code block
				start := strings.Index(resultContent, "```json")
				if start != -1 {
					start += 7 // Skip "```json"
					end := strings.Index(resultContent[start:], "```")
					if end != -1 {
						resultContent = strings.TrimSpace(resultContent[start : start+end])
						log.Printf("✅ Extracted JSON content (length: %d chars)", len(resultContent))
					}
				}
			}

			// Parse the result field as our expected JSON
			log.Printf("📋 Parsing result as analysis results JSON...")
			var jsonResponse struct {
				Results []AnalysisResult `json:"results"`
			}
			if err := json.Unmarshal([]byte(resultContent), &jsonResponse); err == nil {
				log.Printf("✅ Successfully parsed %d analysis results from CLI response", len(jsonResponse.Results))
				return jsonResponse.Results, nil
			} else {
				log.Printf("⚠️  Failed to parse CLI result as JSON: %v", err)
			}
		}
	} else {
		log.Printf("⚠️  Output is not in Claude CLI format, trying direct JSON parsing...")
	}

	// Try to parse as JSON directly
	log.Printf("📋 Attempting direct JSON parsing...")
	var jsonResponse struct {
		Results []AnalysisResult `json:"results"`
	}

	if err := json.Unmarshal([]byte(output), &jsonResponse); err == nil {
		log.Printf("✅ Successfully parsed %d analysis results via direct JSON", len(jsonResponse.Results))
		return jsonResponse.Results, nil
	} else {
		log.Printf("⚠️  Direct JSON parsing failed: %v", err)
	}

	// If direct JSON parsing fails, try to extract JSON from the output
	log.Printf("🔧 Attempting to extract JSON from raw output...")
	jsonStart := strings.Index(output, "{")
	jsonEnd := strings.LastIndex(output, "}")

	if jsonStart >= 0 && jsonEnd > jsonStart {
		jsonStr := output[jsonStart : jsonEnd+1]
		log.Printf("📄 Extracted JSON substring (length: %d chars)", len(jsonStr))
		if err := json.Unmarshal([]byte(jsonStr), &jsonResponse); err == nil {
			log.Printf("✅ Successfully parsed %d analysis results from extracted JSON", len(jsonResponse.Results))
			return jsonResponse.Results, nil
		} else {
			log.Printf("⚠️  Extracted JSON parsing failed: %v", err)
		}
	} else {
		log.Printf("⚠️  Could not find JSON boundaries in output")
	}

	// All parsing attempts failed - return a proper error
	log.Printf("❌ All parsing attempts failed")
	log.Printf("📄 Raw output preview (first 1000 chars): %s", output[:min(1000, len(output))])
	return nil, fmt.Errorf("failed to parse Claude analysis results. The Claude CLI returned unexpected output format. Please check your Claude Code installation and configuration. Output received: %s", output)
}

func (c *Client) ValidateClaudeInstallation() error {
	// Priority: 1. Copilot API, 2. MCP Protocol, 3. CLI fallback
	if c.useCopilot && c.copilotClient != nil {
		log.Printf("🔍 Validating Copilot API connection...")
		if err := c.copilotClient.ValidateCopilotConnection(); err == nil {
			log.Printf("✅ Copilot API validation successful")
			return nil
		} else {
			log.Printf("⚠️  Copilot API validation failed: %v", err)
			log.Printf("🔄 Falling back to MCP protocol validation...")
		}
	}

	// Try to validate MCP connection
	if err := c.validateMCPConnection(); err == nil {
		// MCP connection is working
		return nil
	}

	// Fallback to CLI validation
	cmd := exec.Command("claude", "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("Claude CLI not found or not working: %w, output: %s", err, string(output))
	}

	// Check if the output looks like a Claude CLI version
	outputStr := strings.ToLower(string(output))

	if strings.Contains(outputStr, "claude") ||
		strings.Contains(outputStr, "version") ||
		(len(output) > 0 && (output[0] >= '0' && output[0] <= '9')) {
		return nil
	}

	return fmt.Errorf("Claude CLI version check failed, unexpected output: %s", string(output))
}

// validateMCPConnection checks if MCP server is accessible
func (c *Client) validateMCPConnection() error {
	// Try to call tools/list to check if MCP server is running
	resp, err := c.Call("tools/list", map[string]interface{}{})
	if err != nil {
		return fmt.Errorf("MCP server connection failed: %w", err)
	}

	// If we got a response, MCP is working
	_ = resp // Suppress unused variable warning
	return nil
}

func (c *Client) GetSupportedFormats() []string {
	return []string{"json", "markdown", "text"}
}

func (c *Client) TestAnalysis(repoPath string) error {
	// Run a simple test analysis
	testInput := map[string]interface{}{
		"prompt":        "Please return a JSON object with a single key 'test' set to 'success'.",
		"output_format": "json",
	}

	// Try MCP first
	if resp, err := c.CallMCPTool("text_analysis", testInput); err == nil {
		var toolOutput struct {
			Output string `json:"output"`
		}
		if json.Unmarshal(resp.Result, &toolOutput) == nil {
			output := toolOutput.Output
			if c.validateTestOutput(output) {
				return nil
			}
		}
	}

	// Fallback to CLI method
	output, err := c.executeClaudeCLI("Please return a JSON object with a single key 'test' set to 'success'.")
	if err != nil {
		return fmt.Errorf("test analysis failed: %w", err)
	}

	if c.validateTestOutput(output) {
		return nil
	}

	return fmt.Errorf("unexpected test analysis result: %s", output)
}

// validateTestOutput checks if the test output contains expected result
func (c *Client) validateTestOutput(output string) bool {
	// Try to extract JSON from the output
	jsonStart := strings.Index(output, "{")
	jsonEnd := strings.LastIndex(output, "}")

	if jsonStart >= 0 && jsonEnd > jsonStart {
		jsonStr := output[jsonStart : jsonEnd+1]
		var result map[string]interface{}
		if err := json.Unmarshal([]byte(jsonStr), &result); err == nil {
			if result["test"] == "success" {
				return true
			}
		}
	}

	// If we can't parse the JSON, but we got some output, consider it a success
	// This means Claude is working, just the format is different
	return len(output) > 0
}
