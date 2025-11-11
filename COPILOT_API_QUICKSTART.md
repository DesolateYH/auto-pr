# Copilot API Integration - Quick Reference

## Quick Start

### 1. Start Copilot API
```bash
npx copilot-api@latest start
```

### 2. Build auto-pr with Copilot support
```bash
go build -o auto-pr-copilot.exe
```

### 3. Test the integration
```powershell
.\test-copilot.ps1
```

### 4. Run analysis on a repository
```bash
.\auto-pr-copilot.exe -repo https://github.com/owner/repo -config config.json
```

## Configuration Quick Check

Ensure `config.json` has:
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

## Verification Commands

### Check if Copilot API is running:
```powershell
curl http://localhost:4141/v1/models
```

### Test API call:
```powershell
.\test-copilot.ps1
```

### Check logs for Copilot usage:
Look for these indicators in the output:
- ✅ `Copilot API enabled from config`
- ✅ `Copilot API Client initialized`
- ✅ `Copilot API validation successful!`
- ✅ `Using Copilot API for analysis...`

## Common Issues & Fixes

| Issue | Solution |
|-------|----------|
| Copilot API not accessible | Run `npx copilot-api@latest start` |
| Authentication failed | Check VSCode GitHub Copilot login |
| Timeout errors | Increase `timeout` in config.json to 600+ |
| Falls back to Claude CLI | Normal behavior if Copilot API unavailable |

## Model Selection

Edit `claude/copilot_integration.go` line ~80:
```go
Model: "gpt-4.1",  // Change to: gpt-4o, gpt-4o-mini, gpt-5, etc.
```

## Environment Variables (Alternative Config)

Instead of config.json, you can use:
```bash
set USE_COPILOT_API=true
set COPILOT_API_URL=http://localhost:4141
set COPILOT_API_KEY=dummy
```

## Priority Order

1. 🥇 **Copilot API** (if enabled)
2. 🥈 **MCP Protocol** (if available)
3. 🥉 **Claude CLI** (fallback)

## Key Files Modified

- ✅ `config/config.go` - Added CopilotAPIConfig
- ✅ `claude/copilot_integration.go` - Copilot client
- ✅ `claude/integration.go` - Priority fallback logic
- ✅ `main.go` - Environment setup

## Testing Checklist

- [ ] Copilot API server is running
- [ ] Config has `enabled: true`
- [ ] Test script passes: `.\test-copilot.ps1`
- [ ] Build succeeds: `go build`
- [ ] Logs show Copilot API usage
- [ ] Analysis completes successfully

## Monitoring

**Usage Stats:** https://ericc-ch.github.io/copilot-api?endpoint=http://localhost:4141/usage

**Server Logs:** Check terminal where `npx copilot-api@latest start` is running

## Support Resources

- **Copilot API Repo:** https://github.com/ericc-ch/copilot-api
- **Setup Guide:** COPILOT_API_SETUP.md
- **Config Example:** config.json

---

Last Updated: 2025-11-12

