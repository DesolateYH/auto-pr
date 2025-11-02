package github

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/go-github/v56/github"
	"golang.org/x/oauth2"
)

type Client struct {
	*github.Client
	ctx      context.Context
	tempDir  string
	cleanup  bool
	httpClient *http.Client
}

type RepositoryInfo struct {
	Owner       string
	Name        string
	CloneURL    string
	LocalPath   string
	OriginalOwner string // Original owner before forking (if applicable)
	IsFork      bool     // Whether this is a forked repository
}

type PullRequest struct {
	Title       string
	Description string
	BranchName  string
	Files       map[string]string
	IsDraft     bool
}

func NewClient(token string, timeout int, tempDir string, cleanup bool) *Client {
	ctx := context.Background()

	// Create HTTP client with timeout
	httpClient := &http.Client{
		Timeout: time.Duration(timeout) * time.Millisecond,
	}

	// Create OAuth2 token source
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)

	// Create GitHub client
	ghClient := github.NewClient(tc)

	return &Client{
		Client:     ghClient,
		ctx:        ctx,
		tempDir:    tempDir,
		cleanup:    cleanup,
		httpClient: httpClient,
	}
}

func (c *Client) ParseRepositoryURL(repoURL string) (*RepositoryInfo, error) {
	// Parse various GitHub URL formats
	// https://github.com/owner/repo
	// git@github.com:owner/repo.git
	// https://github.com/owner/repo.git

	var owner, repo string

	if strings.Contains(repoURL, "github.com") {
		if strings.HasPrefix(repoURL, "git@") {
			// git@github.com:owner/repo.git
			parts := strings.Split(repoURL, ":")
			if len(parts) != 2 {
				return nil, fmt.Errorf("invalid SSH URL format")
			}
			path := strings.TrimSuffix(parts[1], ".git")
			pathParts := strings.Split(path, "/")
			if len(pathParts) != 2 {
				return nil, fmt.Errorf("invalid repository path in SSH URL")
			}
			owner, repo = pathParts[0], pathParts[1]
		} else {
			// https://github.com/owner/repo or https://github.com/owner/repo.git
			parts := strings.Split(strings.TrimPrefix(repoURL, "https://github.com/"), "/")
			if len(parts) < 2 {
				return nil, fmt.Errorf("invalid HTTPS URL format")
			}
			owner = parts[0]
			repo = strings.TrimSuffix(parts[1], ".git")
		}
	} else {
		// Assume format "owner/repo"
		parts := strings.Split(repoURL, "/")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid repository format, expected 'owner/repo'")
		}
		owner, repo = parts[0], parts[1]
	}

	if owner == "" || repo == "" {
		return nil, fmt.Errorf("owner and repository name cannot be empty")
	}

	// Create local path
	localPath := filepath.Join(c.tempDir, owner+"-"+repo)

	return &RepositoryInfo{
		Owner:     owner,
		Name:      repo,
		CloneURL:  fmt.Sprintf("https://github.com/%s/%s.git", owner, repo),
		LocalPath: localPath,
	}, nil
}

func (c *Client) ValidateRepository(repo *RepositoryInfo) error {
	_, _, err := c.Client.Repositories.Get(c.ctx, repo.Owner, repo.Name)
	if err != nil {
		return fmt.Errorf("failed to access repository %s/%s: %w", repo.Owner, repo.Name, err)
	}
	return nil
}

// GetAuthenticatedUser returns the authenticated user's information
func (c *Client) GetAuthenticatedUser() (*github.User, error) {
	user, _, err := c.Client.Users.Get(c.ctx, "")
	if err != nil {
		return nil, fmt.Errorf("failed to get authenticated user: %w", err)
	}
	return user, nil
}

// CheckRepositoryPermissions checks if the user has write access to the repository
func (c *Client) CheckRepositoryPermissions(repo *RepositoryInfo) (bool, error) {
	// Get repository permissions
	repoInfo, _, err := c.Client.Repositories.Get(c.ctx, repo.Owner, repo.Name)
	if err != nil {
		return false, fmt.Errorf("failed to get repository info: %w", err)
	}

	// Check if user has push access
	if repoInfo.Permissions != nil && repoInfo.Permissions["push"] {
		return true, nil
	}

	// If permissions are nil or false, check if user is the owner
	authUser, err := c.GetAuthenticatedUser()
	if err != nil {
		return false, err
	}

	if authUser.Login != nil && *authUser.Login == repo.Owner {
		return true, nil
	}

	return false, nil
}

// ForkRepository forks the repository to the authenticated user's account
func (c *Client) ForkRepository(repo *RepositoryInfo) (*RepositoryInfo, error) {
	authUser, err := c.GetAuthenticatedUser()
	if err != nil {
		return nil, fmt.Errorf("failed to get authenticated user: %w", err)
	}

	if authUser.Login == nil {
		return nil, fmt.Errorf("authenticated user login is nil")
	}

	// First check if fork already exists
	existingFork, _, err := c.Client.Repositories.Get(c.ctx, *authUser.Login, repo.Name)
	if err == nil && existingFork.GetFork() && existingFork.GetParent() != nil && existingFork.GetParent().GetFullName() == fmt.Sprintf("%s/%s", repo.Owner, repo.Name) {
		// Fork already exists, use it
		fmt.Printf("Using existing fork: %s/%s\n", *authUser.Login, repo.Name)
		return &RepositoryInfo{
			Owner:         *authUser.Login,
			Name:          repo.Name,
			CloneURL:      *existingFork.CloneURL,
			LocalPath:     filepath.Join(c.tempDir, fmt.Sprintf("%s-%s", *authUser.Login, repo.Name)),
			OriginalOwner: repo.Owner,
			IsFork:        true,
		}, nil
	}

	// Create fork
	fork, _, err := c.Client.Repositories.CreateFork(c.ctx, repo.Owner, repo.Name, nil)
	if err != nil {
		// Provide more helpful error messages for common issues
		if strings.Contains(err.Error(), "403") {
			return nil, fmt.Errorf("failed to fork repository %s/%s: permission denied. Please ensure your GitHub token has the 'repo' scope and you have not exceeded fork limits. Error: %w", repo.Owner, repo.Name, err)
		} else if strings.Contains(err.Error(), "404") {
			return nil, fmt.Errorf("failed to fork repository %s/%s: repository not found or you don't have access. Error: %w", repo.Owner, repo.Name, err)
		} else if strings.Contains(err.Error(), "409") {
			return nil, fmt.Errorf("failed to fork repository %s/%s: repository already exists in your account. Error: %w", repo.Owner, repo.Name, err)
		} else {
			return nil, fmt.Errorf("failed to fork repository %s/%s: %w", repo.Owner, repo.Name, err)
		}
	}

	// Create new repository info for the fork
	forkedRepo := &RepositoryInfo{
		Owner:     *fork.Owner.Login,
		Name:      *fork.Name,
		CloneURL:  *fork.CloneURL,
		LocalPath: filepath.Join(c.tempDir, fmt.Sprintf("%s-%s", *fork.Owner.Login, *fork.Name)),
	}

	return forkedRepo, nil
}

// EnsureWritableRepository ensures we have a writable repository (either original or forked)
func (c *Client) EnsureWritableRepository(repo *RepositoryInfo) (*RepositoryInfo, error) {
	// First check if we have write access to the original repository
	hasWriteAccess, err := c.CheckRepositoryPermissions(repo)
	if err != nil {
		return nil, fmt.Errorf("failed to check repository permissions: %w", err)
	}

	if hasWriteAccess {
		// We have write access, use the original repository
		repo.LocalPath = filepath.Join(c.tempDir, fmt.Sprintf("%s-%s", repo.Owner, repo.Name))
		repo.IsFork = false
		repo.OriginalOwner = ""
		return repo, nil
	}

	// No write access, try to fork the repository
	fmt.Printf("No write access to %s/%s, attempting to fork repository...\n", repo.Owner, repo.Name)
	forkedRepo, err := c.ForkRepository(repo)
	if err != nil {
		// Fork failed, provide manual fork instructions
		return nil, fmt.Errorf(`failed to fork repository automatically: %w

Manual fork workaround:
1. Go to: https://github.com/%s/%s
2. Click the 'Fork' button in the top right
3. Wait for the fork to complete
4. Run the tool again with your fork: ./auto-pr.exe -repo https://github.com/YOUR_USERNAME/%s

Alternative solutions:
- Ensure your GitHub token has the 'repo' scope
- Check if the repository allows forking (some private repos disable it)
- Verify you haven't exceeded GitHub's fork rate limits`, err, repo.Owner, repo.Name, repo.Name)
	}

	// Set fork information
	forkedRepo.IsFork = true
	forkedRepo.OriginalOwner = repo.Owner

	fmt.Printf("Successfully forked to %s/%s\n", forkedRepo.Owner, forkedRepo.Name)
	return forkedRepo, nil
}

// CreatePullRequestFromFork creates a PR from a fork to the original repository
func (c *Client) CreatePullRequestFromFork(forkedRepo *RepositoryInfo, title, description, branchName string) (*github.PullRequest, error) {
	if !forkedRepo.IsFork || forkedRepo.OriginalOwner == "" {
		return nil, fmt.Errorf("repository is not a fork or original owner is not specified")
	}

	// For fork PRs, head must be in format "forkOwner:branchName"
	headBranch := fmt.Sprintf("%s:%s", forkedRepo.Owner, branchName)

	// Debug logging
	log.Printf("Creating PR from fork: head=%s, base=main, target_repo=%s/%s",
		headBranch, forkedRepo.OriginalOwner, forkedRepo.Name)

	// Check if original repository allows PRs
	origRepo, _, err := c.Client.Repositories.Get(c.ctx, forkedRepo.OriginalOwner, forkedRepo.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to get original repository info: %w", err)
	}

	// Check repository settings that might affect PR creation
	if !origRepo.GetAllowSquashMerge() && !origRepo.GetAllowMergeCommit() && !origRepo.GetAllowRebaseMerge() {
		log.Printf("Warning: Original repository %s/%s may have PR restrictions", forkedRepo.OriginalOwner, forkedRepo.Name)
	}

	// Check if repository is archived
	if origRepo.GetArchived() {
		return nil, fmt.Errorf("cannot create PR: repository %s/%s is archived", forkedRepo.OriginalOwner, forkedRepo.Name)
	}

	// Try to detect default branch
	defaultBranch := "main"
	if origRepo.DefaultBranch != nil && *origRepo.DefaultBranch != "" {
		defaultBranch = *origRepo.DefaultBranch
		log.Printf("Using default branch: %s", defaultBranch)
	}

	// Create new pull request
	newPR := &github.NewPullRequest{
		Title:               &title,
		Head:                &headBranch, // Branch in the fork (format: forkOwner:branchName)
		Base:                &defaultBranch, // Target branch in original repo
		Body:                &description,
		Draft:               github.Bool(false), // Can be made configurable
	}

	pr, _, err := c.Client.PullRequests.Create(c.ctx, forkedRepo.OriginalOwner, forkedRepo.Name, newPR)
	if err != nil {
		return nil, fmt.Errorf("failed to create pull request from %s to %s/%s: %w",
			headBranch, forkedRepo.OriginalOwner, forkedRepo.Name, err)
	}

	return pr, nil
}


func (c *Client) CloneRepository(repo *RepositoryInfo) error {
	// Create temp directory
	if err := os.MkdirAll(c.tempDir, 0755); err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}

	// Check if repository already exists locally
	if _, err := os.Stat(repo.LocalPath); err == nil {
		// Repository exists, remove it first
		if err := os.RemoveAll(repo.LocalPath); err != nil {
			return fmt.Errorf("failed to remove existing repository: %w", err)
		}
	}

	// Clone repository using git command
	cmd := []string{"git", "clone", repo.CloneURL, repo.LocalPath}
	if err := c.runCommand(cmd...); err != nil {
		return fmt.Errorf("failed to clone repository: %w", err)
	}

	return nil
}

func (c *Client) CleanupRepository(repo *RepositoryInfo) error {
	if !c.cleanup {
		return nil
	}

	if repo.LocalPath != "" {
		return os.RemoveAll(repo.LocalPath)
	}
	return nil
}

func (c *Client) CreatePullRequest(repo *RepositoryInfo, pr *PullRequest) (*github.PullRequest, error) {
	// Create a new branch
	branchRef := fmt.Sprintf("refs/heads/%s", pr.BranchName)

	// Get default branch to base off of
	repoInfo, _, err := c.Client.Repositories.Get(c.ctx, repo.Owner, repo.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to get repository info: %w", err)
	}

	defaultBranch := repoInfo.GetDefaultBranch()

	// Get the base branch reference
	baseBranchRef := fmt.Sprintf("refs/heads/%s", defaultBranch)
	baseRef, _, err := c.Client.Git.GetRef(c.ctx, repo.Owner, repo.Name, baseBranchRef)
	if err != nil {
		return nil, fmt.Errorf("failed to get base branch reference: %w", err)
	}

	// Create new branch reference
	newRef := &github.Reference{
		Ref:    &branchRef,
		Object: baseRef.Object,
	}

	_, _, err = c.Client.Git.CreateRef(c.ctx, repo.Owner, repo.Name, newRef)
	if err != nil {
		return nil, fmt.Errorf("failed to create branch: %w", err)
	}

	// Create and update files in the new branch
	for filePath, content := range pr.Files {
		// Create/update file
		opts := &github.RepositoryContentFileOptions{
			Message: github.String(fmt.Sprintf("Update %s", filepath.Base(filePath))),
			Content: []byte(content),
			Branch:  &pr.BranchName,
		}

		_, _, err = c.Client.Repositories.CreateFile(c.ctx, repo.Owner, repo.Name, filePath, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to create file %s: %w", filePath, err)
		}
	}

	// Create pull request
	newPR := &github.NewPullRequest{
		Title:               &pr.Title,
		Head:                &pr.BranchName,
		Base:                &defaultBranch,
		Body:                &pr.Description,
		Draft:               &pr.IsDraft,
		MaintainerCanModify: github.Bool(true),
	}

	pullRequest, _, err := c.Client.PullRequests.Create(c.ctx, repo.Owner, repo.Name, newPR)
	if err != nil {
		return nil, fmt.Errorf("failed to create pull request: %w", err)
	}

	return pullRequest, nil
}

func (c *Client) GetFileContent(repo *RepositoryInfo, filePath string, branch string) (string, error) {
	fileContent, _, _, err := c.Client.Repositories.GetContents(c.ctx, repo.Owner, repo.Name, filePath, &github.RepositoryContentGetOptions{
		Ref: branch,
	})
	if err != nil {
		return "", fmt.Errorf("failed to get file content: %w", err)
	}

	if fileContent == nil {
		return "", fmt.Errorf("file not found")
	}

	content, err := fileContent.GetContent()
	if err != nil {
		return "", fmt.Errorf("failed to decode file content: %w", err)
	}

	return content, nil
}

func (c *Client) ListFiles(repo *RepositoryInfo, branch string, path string) ([]*github.RepositoryContent, error) {
	_, dirContent, _, err := c.Client.Repositories.GetContents(c.ctx, repo.Owner, repo.Name, path, &github.RepositoryContentGetOptions{
		Ref: branch,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list directory contents: %w", err)
	}

	return dirContent, nil
}

func (c *Client) runCommand(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)

	// Capture output for debugging
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("command failed: %s, stderr: %s", err.Error(), stderr.String())
	}

	return nil
}