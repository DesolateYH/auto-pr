package claude

import (
	"auto-pr/config"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// CopilotOpenAIRequest OpenAI兼容的请求结构
type CopilotOpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream,omitempty"`
}

// Message OpenAI消息结构
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CopilotOpenAIResponse OpenAI兼容的响应结构
type CopilotOpenAIResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice OpenAI选择结构
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage OpenAI使用统计结构
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// CopilotClient Copilot API客户端
type CopilotClient struct {
	config config.CopilotAPIConfig
	client *http.Client
}

// NewCopilotClient 创建Copilot API客户端
func NewCopilotClient(config config.CopilotAPIConfig) *CopilotClient {
	// 设置默认值
	if config.BaseURL == "" {
		config.BaseURL = "http://localhost:4141" // copilot-api默认端口
	}
	if config.Timeout <= 0 {
		config.Timeout = 300 // 5分钟默认超时
	}

	return &CopilotClient{
		config: config,
		client: &http.Client{
			Timeout: time.Duration(config.Timeout) * time.Second,
		},
	}
}

// ExecuteWithCopilot 使用Copilot API执行分析
func (c *CopilotClient) ExecuteWithCopilot(prompt string) (string, error) {
	log.Printf("🚀 Starting Copilot API analysis...")
	log.Printf("🔧 Using Copilot API at: %s", c.config.BaseURL)

	// 构建OpenAI兼容的请求
	request := CopilotOpenAIRequest{
		Model: "gpt-4.1", // 使用Copilot提供的模型
		Messages: []Message{
			{
				Role:    "system",
				Content: "You are an expert code analysis assistant. Please analyze the provided repository and return results in the specified JSON format.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Stream: false,
	}

	// 序列化请求
	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	log.Printf("📤 Sending request to Copilot API (prompt length: %d chars)", len(prompt))

	// 创建HTTP请求
	req, err := http.NewRequest("POST", c.config.BaseURL+"/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	if c.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	}

	startTime := time.Now()

	// 发送请求
	resp, err := c.client.Do(req)
	if err != nil {
		executionTime := time.Since(startTime)
		log.Printf("❌ Copilot API request failed after %v: %v", executionTime, err)
		return "", fmt.Errorf("failed to call Copilot API: %w", err)
	}
	defer resp.Body.Close()

	executionTime := time.Since(startTime)
	log.Printf("✅ Copilot API request completed in %v", executionTime)

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	log.Printf("📤 Copilot API response length: %d characters", len(body))
	log.Printf("📊 Status code: %d", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		log.Printf("📄 Error response: %s", string(body))
		return "", fmt.Errorf("Copilot API returned status %d: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var apiResponse CopilotOpenAIResponse
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		log.Printf("⚠️  Failed to parse API response as JSON: %v", err)
		log.Printf("📄 Raw response: %s", string(body))
		return string(body), nil // 返回原始响应让上层解析
	}

	if len(apiResponse.Choices) == 0 {
		return "", fmt.Errorf("no choices in Copilot API response")
	}

	content := apiResponse.Choices[0].Message.Content
	log.Printf("✅ Successfully extracted content from Copilot API response")

	return content, nil
}

// ValidateCopilotConnection 验证Copilot API连接
func (c *CopilotClient) ValidateCopilotConnection() error {
	log.Printf("🔍 Testing Copilot API connection...")

	// 发送一个简单的测试请求
	testRequest := CopilotOpenAIRequest{
		Model: "gpt-4.1",
		Messages: []Message{
			{
				Role:    "user",
				Content: "Please respond with a simple JSON object: {\"test\": \"success\"}",
			},
		},
		Stream: false,
	}

	jsonData, err := json.Marshal(testRequest)
	if err != nil {
		return fmt.Errorf("failed to marshal test request: %w", err)
	}

	req, err := http.NewRequest("POST", c.config.BaseURL+"/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create test request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to connect to Copilot API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Copilot API returned status %d: %s", resp.StatusCode, string(body))
	}

	log.Printf("✅ Copilot API connection validated successfully")
	return nil
}
