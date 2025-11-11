# MCP Integration Configuration

This document explains how to configure and use the updated MCP (Model Context Protocol) integration with Claude Code.

## Overview

The updated `claude/integration.go` now supports both MCP protocol communication and fallback to CLI execution. This provides better performance, reliability, and standards compliance when working with Claude Code.

## Configuration

### Environment Variables

- `MCP_SERVER_URL`: URL of the MCP server (default: `http://localhost:8000`)
- `MCP_API_KEY`: Optional API key for authentication

### Setting up MCP Server

1. **Start Claude Code MCP server:**
   ```bash
   claude mcp serve --port 8000
   ```

2. **Or use a custom MCP server URL:**
   ```bash
   export MCP_SERVER_URL=http://localhost:3000
   ```

## How it Works

### MCP Protocol (Preferred)
- Uses HTTP POST requests to `/mcp/v1/call` endpoint
- Implements standard JSON-RPC 2.0 protocol
- Supports session management and tool calling
- Better error handling and timeout management

### CLI Fallback
- If MCP server is not available, automatically falls back to command line execution
- Maintains backward compatibility with existing setups
- Uses `exec.Command("claude", ...)` for direct CLI interaction

## Code Changes

### New Structures
- `MCPRequest`: JSON-RPC request structure
- `MCPResponse`: JSON-RPC response structure
- `MCPClient`: HTTP client for MCP communication

### New Methods
- `NewMCPClient()`: Creates MCP client instance
- `Call()`: Sends JSON-RPC calls to MCP server
- `CreateSession()`: Creates MCP session for tool usage
- `CallMCPTool()`: Calls specific tools via MCP
- `validateMCPConnection()`: Tests MCP server connectivity

### Updated Methods
- `AnalyzeRepository()`: Now tries MCP first, falls back to CLI
- `executeClaude()`: Updated to use MCP protocol
- `TestAnalysis()`: Enhanced to test both MCP and CLI
- `ValidateClaudeInstallation()`: Checks MCP connection first

## Usage Examples

### Basic Usage (No Changes Required)
```go
client := claude.NewClient(prompt, "json", 30000)
results, err := client.AnalyzeRepository("/path/to/repo")
```

### Custom MCP Server
```go
// Set environment variable
os.Setenv("MCP_SERVER_URL", "http://custom-mcp-server:9000")

// Or create client with custom URL directly
mcpClient := claude.NewMCPClient("http://custom-server:9000", "your-api-key")
client := &claude.Client{
    MCPClient: mcpClient,
    // ... other fields
}
```

## Testing

To test the MCP integration:

1. **Start MCP server:**
   ```bash
   claude mcp serve --port 8000
   ```

2. **Test connection:**
   ```go
   err := client.ValidateClaudeInstallation()
   if err != nil {
       log.Printf("MCP connection failed: %v", err)
   }
   ```

3. **Test analysis:**
   ```go
   err := client.TestAnalysis("/path/to/repo")
   ```

## Benefits

1. **Standards Compliance**: Follows official MCP JSON-RPC specification
2. **Better Performance**: HTTP communication is more efficient than CLI calls
3. **Session Management**: Proper session handling for complex workflows
4. **Error Handling**: Standardized error responses and retry logic
5. **Backward Compatibility**: Existing code continues to work unchanged
6. **Flexibility**: Supports both local and remote MCP servers

## Troubleshooting

### MCP Connection Issues
- Check if MCP server is running: `curl http://localhost:8000/mcp/v1/call`
- Verify environment variables: `echo $MCP_SERVER_URL`
- Check network connectivity and firewall settings

### Fallback Behavior
- If MCP fails, the system automatically falls back to CLI execution
- Check logs to see which method is being used
- CLI fallback requires `claude` command in PATH

## Migration Guide

No code changes are required for existing users. The integration will automatically:
1. Try MCP protocol first if server is available
2. Fall back to CLI execution if MCP is not available
3. Maintain all existing functionality and performance

For new deployments, consider setting up an MCP server for better performance and reliability.