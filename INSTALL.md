# Installation Guide

## Quick Start

### 1. Prerequisites

- **Go 1.19+** - [Install Go](https://golang.org/dl/)
- **Claude Code CLI** - [Install Claude Code](https://docs.claude.com/claude-code/installation)
- **Git** - [Install Git](https://git-scm.com/downloads)
- **GitHub Personal Access Token** - [Create Token](https://github.com/settings/tokens)

### 2. Installation Methods

#### Method A: Build from Source (Recommended)

```bash
# Clone the repository
git clone https://github.com/yourusername/auto-pr.git
cd auto-pr

# Install dependencies and build
make deps
make build

# Or using go directly
go mod tidy
go build -o auto-pr main.go
```

#### Method B: Download Pre-built Binary

1. Go to the [Releases page](https://github.com/yourusername/auto-pr/releases)
2. Download the appropriate binary for your platform
3. Extract and place it in your PATH

### 3. Configuration

#### Set Environment Variables

```bash
# Required: GitHub token
export GITHUB_TOKEN="your-github-personal-access-token"

# Optional: Log level
export AUTO_PR_LOG_LEVEL="info"

# Optional: Temp directory
export AUTO_PR_TEMP_DIR="/tmp/auto-pr"
```

#### Create Configuration File (Optional)

```bash
# Copy example configuration
cp config.example.json config.json

# Edit the configuration
nano config.json
```

### 4. Verify Installation

```bash
# Check version
./auto-pr -version

# Show help
./auto-pr -help
```

### 5. First Run

```bash
# Run analysis on a test repository (dry run)
./auto-pr -repo https://github.com/octocat/Hello-World -dry-run -verbose
```

## Platform-Specific Instructions

### Windows

1. Install [Git for Windows](https://git-scm.com/download/win)
2. Install [Claude Code for Windows](https://docs.claude.com/claude-code/installation#windows)
3. Add auto-pr.exe to your PATH or run from the directory

```powershell
# Set environment variable in PowerShell
$env:GITHUB_TOKEN="your-token-here"

# Or set permanently
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "your-token-here", "User")
```

### macOS

```bash
# Install using Homebrew (if available)
brew install go git

# Install Claude Code
# Follow the official installation guide

# Build
make build
sudo cp auto-pr /usr/local/bin/
```

### Linux

```bash
# Install dependencies
sudo apt update
sudo apt install golang git

# Build
make build
sudo cp auto-pr /usr/local/bin/
```

## GitHub Token Setup

1. Go to GitHub Settings → Developer settings → Personal access tokens
2. Click "Generate new token (classic)"
3. Set the following scopes:
   - ✅ `repo` (Full control of private repositories)
   - ✅ `workflow` (Update GitHub Action workflows)
4. Copy the token and set it as environment variable

## Claude Code Setup

1. Install Claude Code CLI following the [official guide](https://docs.claude.com/claude-code/installation)
2. Verify installation:
   ```bash
   claude --version
   ```
3. Test Claude Code:
   ```bash
   claude "Hello, can you help me?"
   ```

## Troubleshooting

### Common Issues

1. **"Claude CLI not found"**
   - Make sure Claude Code is installed and in your PATH
   - Run `claude --version` to verify

2. **"GitHub token required"**
   - Set the GITHUB_TOKEN environment variable
   - Ensure the token has the required scopes

3. **"Permission denied"**
   - Check that the GitHub token has repository access
   - Verify the repository exists and is accessible

4. **"Build failed"**
   - Ensure you have Go 1.19+ installed
   - Run `go version` to check

### Getting Help

- Check the [README.md](README.md) for usage examples
- Create an issue on GitHub for bug reports
- Review the logs with `-verbose` flag for debugging

## Next Steps

Once installed, you can:

1. Try a dry run on your own repository
2. Configure the analysis scope for your needs
3. Set up automated runs using CI/CD
4. Customize the PR templates

See the [README.md](README.md) for detailed usage instructions.