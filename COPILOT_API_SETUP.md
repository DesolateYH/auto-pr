# Copilot API Integration Guide

This document explains how the auto-pr tool has been integrated with [copilot-api](https://github.com/ericc-ch/copilot-api) to use GitHub Copilot for code analysis instead of Claude Code.

## Overview

The auto-pr tool now supports using GitHub Copilot API as the primary analysis engine. The integration uses the OpenAI-compatible API provided by `copilot-api`, which runs locally and uses your GitHub Copilot subscription.

## Architecture

The system uses a **priority-based fallback mechanism**:

1. **Copilot API** (Primary) - Uses GitHub Copilot via local API
2. **MCP Protocol** (Secondary) - Uses Claude via MCP server
3. **Claude CLI** (Fallback) - Uses Claude Code CLI directly

## Prerequisites

1. **GitHub Copilot Subscription** - Active GitHub Copilot subscription
2. **Node.js** - Required to run copilot-api
3. **Visual Studio Code** - Copilot API uses VSCode authentication

## Installation & Setup

### 1. Start Copilot API Server

```bash
npx copilot-api@latest start
```

This will:
- Start the API server on `http://localhost:4141`
- Authenticate using your VSCode GitHub Copilot credentials
- Display available models (gpt-4.1, gpt-4o, etc.)

### 2. Configure auto-pr

The `config.json` file already includes Copilot API configuration:

```json
{
  "claude": {
    "copilot_api": {
      "enabled": true,
      "base_url": "http://localhost:4141",
      "api_key": "dummy",
      "timeout": 300
    }
  }
}
```

**Configuration Options:**
- `enabled`: Set to `true` to use Copilot API
- `base_url`: URL where copilot-api is running (default: `http://localhost:4141`)
- `api_key`: API key (use "dummy" for local copilot-api)
- `timeout`: Request timeout in seconds (default: 300)

### 3. Verify Setup

Run the test script to verify everything is working:

```bash
.\test-copilot.ps1
```

This script will:
- Check if Copilot API is accessible
- Verify configuration settings
- Test a simple API call
- Confirm the integration is ready

## How It Works

### Code Flow

1. **Configuration Loading** (`main.go`)
   - Loads `config.json`
   - If `copilot_api.enabled` is true, sets environment variables:
     - `USE_COPILOT_API=true`
     - `COPILOT_API_URL=<base_url>`
     - `COPILOT_API_KEY=<api_key>`

2. **Client Initialization** (`claude/integration.go`)
   - `NewClient()` checks environment variables
   - Creates `CopilotClient` if enabled
   - Sets up fallback clients (MCP, CLI)

3. **Analysis Execution** (`claude/integration.go`)
   - `executeClaude()` tries Copilot API first
   - If Copilot fails, falls back to MCP protocol
   - If MCP fails, falls back to Claude CLI

4. **API Communication** (`claude/copilot_integration.go`)
   - `ExecuteWithCopilot()` sends requests to copilot-api
   - Uses OpenAI-compatible chat completions endpoint
   - Returns structured JSON analysis results

### Request Format

The system sends requests to `/v1/chat/completions`:

```json
{
  "model": "gpt-4.1",
  "messages": [
    {
      "role": "system",
      "content": "You are an expert code analysis assistant..."
    },
    {
      "role": "user",
      "content": "<repository analysis prompt>"
    }
  ],
  "stream": false
}
```

## Available Models

The copilot-api provides several models:
- `gpt-4.1` - Recommended for code analysis
- `gpt-4o` - Optimized version
- `gpt-4o-mini` - Faster, lighter version
- `gpt-5` - Latest model (if available)

To change the model, edit `claude/copilot_integration.go`:

```go
request := CopilotOpenAIRequest{
    Model: "gpt-4.1", // Change this to your preferred model
    // ...
}
```

## Usage

### Basic Usage

```bash
.\auto-pr-copilot.exe -repo https://github.com/owner/repo -config config.json
```

### Verify Copilot API is Being Used

Look for these log messages:

```
🚀 Copilot API enabled from config - Base URL: http://localhost:4141
🚀 Copilot API Client initialized - URL: http://localhost:4141
🔍 Validating Copilot API connection...
✅ Copilot API validation successful!
🚀 Using Copilot API for analysis...
✅ Copilot API call successful, output length: XXXX characters
```

### Troubleshooting

#### Copilot API Not Accessible

```
❌ Copilot API is not accessible at http://localhost:4141
```

**Solution:** Make sure copilot-api is running:
```bash
npx copilot-api@latest start
```

#### Authentication Errors

```
❌ Copilot API returned status 401
```

**Solution:** Copilot-api uses VSCode authentication. Make sure:
1. VSCode is installed
2. GitHub Copilot extension is installed in VSCode
3. You're logged in to GitHub in VSCode
4. Your Copilot subscription is active

#### Timeout Errors

```
❌ Copilot API request failed: timeout
```

**Solution:** Increase timeout in `config.json`:
```json
{
  "claude": {
    "copilot_api": {
      "timeout": 600
    }
  }
}
```

#### Falling Back to Claude CLI

If you see:
```
⚠️ Copilot API call failed: ..., attempting fallback methods...
```

The system will automatically try MCP protocol or Claude CLI. This is expected behavior if:
- Copilot API is not running
- Network issues occur
- The API returns an error

## Benefits of Copilot API Integration

1. **No Claude CLI Required** - No need to install Claude Code CLI
2. **Uses Existing Subscription** - Leverages your GitHub Copilot subscription
3. **Local Processing** - All API calls go through local server
4. **Fast & Reliable** - Direct API access with fallback options
5. **Multiple Models** - Access to various GPT models

## Monitoring Usage

You can monitor your Copilot API usage at:
```
https://ericc-ch.github.io/copilot-api?endpoint=http://localhost:4141/usage
```

## Code Structure

### Key Files

- `config/config.go` - Configuration structure with CopilotAPIConfig
- `claude/copilot_integration.go` - Copilot API client implementation
- `claude/integration.go` - Main Claude client with fallback logic
- `main.go` - Environment setup and initialization
- `test-copilot.ps1` - Test script for validation

### Key Functions

- `NewCopilotClient()` - Creates Copilot API client
- `ExecuteWithCopilot()` - Sends analysis request to Copilot API
- `ValidateCopilotConnection()` - Tests Copilot API connectivity
- `executeClaude()` - Main execution with priority fallback

## Security Notes

- The API key "dummy" is used because copilot-api doesn't require authentication when running locally
- All communication stays on localhost
- GitHub Copilot authentication is handled by VSCode

## Performance Tips

1. **Keep copilot-api Running** - Start it once and keep it running for multiple analysis runs
2. **Use Appropriate Model** - `gpt-4.1` for best results, `gpt-4o-mini` for faster analysis
3. **Adjust Timeout** - Set higher timeout for large repositories (600+ seconds)

## Next Steps

1. Run `.\test-copilot.ps1` to verify setup
2. Start copilot-api: `npx copilot-api@latest start`
3. Run auto-pr: `.\auto-pr-copilot.exe -repo <your-repo>`
4. Monitor logs for Copilot API usage confirmation

## Support

For issues with:
- **copilot-api**: See https://github.com/ericc-ch/copilot-api
- **auto-pr integration**: Check logs for specific error messages
- **GitHub Copilot**: Check your subscription status

---

**Note**: This integration was completed on 2025-11-12 and uses copilot-api's OpenAI-compatible API endpoints.

