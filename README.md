# Auto-PR

Automated Pull Request Creator using AI-powered code analysis. This tool automatically analyzes GitHub repositories for potential optimizations, bugs, security vulnerabilities, and code improvements, then creates draft pull requests with the suggested fixes.

## ✨ New: GitHub Copilot API Integration

Auto-PR now supports **GitHub Copilot API** as the primary analysis engine! Use your existing GitHub Copilot subscription for code analysis without needing Claude Code CLI.

🚀 **Quick Start with Copilot:**
```bash
# 1. Start Copilot API
npx copilot-api@latest start

# 2. Run auto-pr (config.json already has Copilot enabled)
.\auto-pr-copilot.exe -repo https://github.com/owner/repo -config config.json
```

📚 **See:** [COPILOT_API_SETUP.md](COPILOT_API_SETUP.md) | [COPILOT_API_QUICKSTART.md](COPILOT_API_QUICKSTART.md)

## Features

- **🤖 AI-Powered Analysis**: Use GitHub Copilot API or Claude Code for intelligent code analysis
- **🔄 Smart Fallback**: Automatically falls back to MCP protocol or Claude CLI if Copilot API is unavailable
- **🔍 Comprehensive Analysis**: Detects performance issues, security vulnerabilities, code style improvements, dependency updates, and more
- **🌐 Multi-language Support**: Analyze repositories written in any programming language
- **📝 Automated PR Creation**: Creates draft pull requests with detailed descriptions and code changes
- **⚙️ Configurable Scopes**: Focus on specific types of issues (security, performance, code quality, etc.)
- **🔗 GitHub Integration**: Seamlessly works with GitHub repositories and APIs
- **🔀 Automatic Forking**: Automatically forks repositories when you don't have write access, then creates PRs back to the original repository
- **👀 Dry Run Mode**: Preview what PRs would be created without actually creating them

## Installation

### Prerequisites

1. **Go**: Go 1.19 or later
2. **Git**: Git command line tool
3. **GitHub Token**: Personal access token with repository access
4. **Analysis Engine** (choose one):
   - **Option A: GitHub Copilot API** (Recommended)
     - Active GitHub Copilot subscription
     - Node.js installed
     - Visual Studio Code with Copilot extension
   - **Option B: Claude Code**
     - Claude Code CLI tool installed and configured

### Option A: Setup with Copilot API (Recommended)

```bash
# 1. Clone the repository
git clone https://github.com/yourusername/auto-pr.git
cd auto-pr

# 2. Install dependencies
go mod tidy

# 3. Build the executable
go build -o auto-pr-copilot.exe

# 4. Start Copilot API (in a separate terminal)
npx copilot-api@latest start

# 5. Test the integration
.\test-copilot.ps1

# 6. Run analysis
.\auto-pr-copilot.exe -repo https://github.com/owner/repo -config config.json
```

**Note:** The `config.json` already has Copilot API enabled by default.

### Option B: Setup with Claude Code

Follow the official Claude Code installation guide: https://docs.claude.com/claude-code/installation

```bash
git clone https://github.com/yourusername/auto-pr.git
cd auto-pr
go mod tidy
go build -o auto-pr main.go
```

Then disable Copilot API in `config.json`:
```json
{
  "claude": {
    "copilot_api": {
      "enabled": false
    }
  }
}
```

## Configuration

### Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `GITHUB_TOKEN` | GitHub personal access token | Yes |
| `AUTO_PR_LOG_LEVEL` | Log level (debug, info, warn, error) | No |
| `AUTO_PR_TEMP_DIR` | Temporary directory for clones | No |

### Configuration File

Create a configuration file (optional):

```json
{
  "github": {
    "token": "your-github-token",
    "base_url": "https://api.github.com",
    "timeout": 30000
  },
  "claude": {
    "analysis_prompt": "Please analyze this repository for potential optimizations...",
    "output_format": "json",
    "timeout": 60000
  },
  "analysis": {
    "scope": "comprehensive",
    "max_files": 100,
    "exclude_patterns": [
      "*.log",
      "*.tmp",
      "node_modules/*",
      ".git/*",
      "vendor/*"
    ]
  },
  "pr": {
    "create_drafts": true,
    "branch_prefix": "auto-pr/",
    "pr_title_template": "Auto-PR: {{.Category}} - {{.Title}}",
    "pr_body_template": "## Summary\n\n{{.Description}}..."
  },
  "general": {
    "log_level": "info",
    "temp_dir": "/tmp/auto-pr",
    "cleanup_temp": true
  }
}
```

## Usage

### Basic Usage

```bash
# Analyze repository and create draft PRs
./auto-pr -repo https://github.com/owner/repo

# Using owner/repo format
./auto-pr -repo owner/repo
```

### Analysis Scopes

```bash
# Comprehensive analysis (default)
./auto-pr -repo owner/repo -scope comprehensive

# Security-focused analysis
./auto-pr -repo owner/repo -scope security

# Performance-focused analysis
./auto-pr -repo owner/repo -scope performance

# Code quality analysis
./auto-pr -repo owner/repo -scope code_quality

# Dependency analysis
./auto-pr -repo owner/repo -scope dependencies
```

### Dry Run Mode

Preview what PRs would be created without actually creating them:

```bash
./auto-pr -repo owner/repo -dry-run
```

### Other Options

```bash
# Create regular (non-draft) PRs
./auto-pr -repo owner/repo -draft=false

# Use custom configuration file
./auto-pr -repo owner/repo -config ./my-config.json

# Enable verbose logging
./auto-pr -repo owner/repo -verbose

# Show version
./auto-pr -version
```

## Command Line Options

| Option | Description | Default |
|--------|-------------|---------|
| `-repo` | GitHub repository URL or owner/repo | Required |
| `-config` | Path to configuration file | |
| `-scope` | Analysis scope | `comprehensive` |
| `-dry-run` | Run analysis without creating PRs | `false` |
| `-draft` | Create draft PRs | `true` |
| `-verbose` | Enable verbose logging | `false` |
| `-version` | Show version information | |

## Analysis Categories

The tool can detect and create PRs for the following types of issues:

### Security
- Security vulnerabilities
- Insecure coding practices
- Dependency security issues
- Authentication/authorization problems

### Performance
- Performance bottlenecks
- Inefficient algorithms
- Memory leaks
- Database optimization opportunities

### Code Quality
- Code style violations
- Best practice deviations
- Code duplication
- Maintainability issues

### Dependencies
- Outdated dependencies
- Security updates
- Version conflicts
- Unused dependencies

### Documentation
- Missing or outdated documentation
- API documentation issues
- README improvements

### Architecture
- Design pattern violations
- Architectural improvements
- Code organization issues

## Example Output

### Analysis Summary
```
============================================================
ANALYSIS SUMMARY
============================================================
Repository: owner/repo
Duration: 2m45s

Issues Found:
  Total: 15
  Critical: 2
  High Priority: 5
  Medium Priority: 6
  Low Priority: 2

Files Affected: 8
PRs Recommended: 4

Categories:
  Security: 2
  Performance: 3
  Code Quality: 7
  Documentation: 3

Detailed Results:
  1. Security - SQL Injection Vulnerability (Priority: critical, Issues: 2, Files: 1)
  2. Performance - Inefficient Database Query (Priority: high, Issues: 1, Files: 1)
  3. Code Quality - Function Too Complex (Priority: medium, Issues: 4, Files: 3)
  4. Documentation - Missing API Documentation (Priority: low, Issues: 1, Files: 2)
```

### Final Summary
```
============================================================
FINAL SUMMARY
============================================================
Repository: owner/repo
Total Duration: 3m15s (analysis: 2m45s, PR creation: 30s)

PR Creation Results:
  Total Attempts: 4
  Successful: 3
  Failed: 1
  Skipped: 0

Created PRs:
  • https://github.com/owner/repo/pull/123
    Auto-PR: Security - SQL Injection Vulnerability
  • https://github.com/owner/repo/pull/124
    Auto-PR: Performance - Inefficient Database Query
  • https://github.com/owner/repo/pull/125
    Auto-PR: Code Quality - Function Too Complex

Failed PRs:
  • Documentation - Missing API Documentation: failed to create pull request: validation failed
```

## How It Works

1. **Repository Access Check**: The tool checks if you have write access to the target repository
2. **Automatic Forking (if needed)**: If you don't have write access, the tool automatically forks the repository to your account
3. **Repository Cloning**: The tool clones the repository (original or forked) to a temporary directory
4. **Claude Code Analysis**: Uses Claude Code to analyze the codebase for issues and improvements
5. **Result Processing**: Processes Claude's analysis results and filters them based on configuration
6. **PR Creation**: Creates draft pull requests:
   - If you have write access: Creates PR directly in the original repository
   - If repository was forked: Creates PR from your fork back to the original repository
7. **Cleanup**: Removes temporary files and cloned repositories

## GitHub Token Setup

1. Go to GitHub Settings → Developer settings → Personal access tokens
2. Generate a new token with the following scopes:
   - `repo` (Full control of private repositories) **Required for forking and PR creation**
   - `workflow` (Update GitHub Action workflows) - Optional
3. **Important Notes**:
   - The `repo` scope is **essential** for automatic forking functionality
   - Without proper permissions, you'll see "403 Resource not accessible" errors
   - Make sure your account hasn't exceeded fork rate limits
4. Set the token as an environment variable:
   ```bash
   export GITHUB_TOKEN=your_token_here
   ```
   **Or on Windows**:
   ```powershell
   $env:GITHUB_TOKEN = "your_token_here"
   ```

## Troubleshooting

### Common Issues

#### 1. "403 Resource not accessible by personal access token"
**Problem**: Your GitHub token lacks the necessary permissions.

**Solution**:
- Ensure your token has the `repo` scope
- Check if the repository is private and you have access
- Verify you haven't exceeded GitHub's API rate limits

#### 2. "failed to fork repository: permission denied"
**Problem**: Cannot fork the target repository automatically.

**Solutions**:

**Option A: Fix Token Permissions**
- Ensure your token has the `repo` scope
- Check if the repository allows forking (some private repositories disable forking)
- Verify you haven't exceeded fork limits for your account

**Option B: Manual Fork (Recommended)**
If automatic forking fails, you can manually fork the repository:

1. **Fork Manually**:
   - Go to: https://github.com/owner/repository-name
   - Click the "Fork" button in the top right corner
   - Wait for the fork to complete

2. **Use Your Fork**:
   ```bash
   ./auto-pr.exe -repo https://github.com/YOUR_USERNAME/repository-name
   ```

The tool will detect that you're using your own fork and create the PR back to the original repository automatically.

#### 3. Claude CLI timeout issues
**Problem**: Analysis takes too long and times out.

**Solution**:
- Increase the timeout in your configuration file:
  ```json
  {
    "claude": {
      "timeout": 180000
    }
  }
  ```
- Use a more focused analysis scope (`-scope security` or `-scope performance`)

#### 4. "Claude validation failed"
**Problem**: Claude Code CLI is not properly installed or configured.

**Solution**:
- Install Claude Code: https://docs.claude.com/claude-code/installation
- Run `claude --version` to verify installation
- Check Claude Code authentication

## Limitations

- Requires Claude Code CLI to be installed and configured
- Analysis quality depends on Claude Code's capabilities
- Large repositories may take longer to analyze
- Some complex refactorings may require human review
- Rate limiting may occur with many API calls
- Fork functionality requires proper GitHub token permissions

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

- Create an issue for bug reports or feature requests
- Check the documentation for common questions
- Review the logs for troubleshooting information

## Changelog

### v1.0.0
- Initial release
- Basic repository analysis and PR creation
- Support for multiple analysis scopes
- Configuration file support
- Dry run mode
- Comprehensive logging