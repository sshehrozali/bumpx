package gitops

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/google/go-github/v39/github"
	"golang.org/x/oauth2"
)

func CloneOrPull(repoName string, repoSlug string, path string, GITHUB_TOKEN string) error {
	repoURL := fmt.Sprintf("https://%s@github.com/%s.git", GITHUB_TOKEN, repoSlug)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Println("> ⏳ Cloning", repoName)

        cmd := exec.Command("git", "clone", repoURL, path)

        if err := cmd.Run(); err != nil {
            return fmt.Errorf("git clone failed: %w", err)
        }
	}

	fmt.Println("Pulling latest in", path)
	return exec.Command("git", "-C", path, "pull").Run()
}

func BranchExistsRemote(path, branch string) (bool, error) {
    cmd := exec.Command("git", "ls-remote", "--heads", "origin", branch)
    
    cmd.Dir = path
    out, err := cmd.Output()
    
    if err != nil {
        return false, fmt.Errorf("git branch checking failed: %w", err)
    }
    return len(out) > 0, nil
}

func CreateBranch(path, branch string) error {
	cmd := exec.Command("git", "checkout", "-b", branch)
	cmd.Dir = path
	return cmd.Run()
}

func CommitAndPush(path string, repoUrl string, branch string, version string, GITHUB_TOKEN string) error {
	// Set remote using bot token (e.g. https://<token>@github.com/org/repo.git)
	remoteURL := fmt.Sprintf("https://%s@github.com/%s.git", GITHUB_TOKEN, repoUrl)

	setRemote := exec.Command("git", "remote", "set-url", "origin", remoteURL)
	setRemote.Dir = path
	if err := setRemote.Run(); err != nil {
		return fmt.Errorf("failed to set remote with bot token: %w", err)
	}

	// Git identity env
	env := os.Environ()
	env = append(env,
		"GIT_AUTHOR_NAME=bz-autobot",
		"GIT_AUTHOR_EMAIL=bz-autobot@bazaar.com",
		"GIT_COMMITTER_NAME=bz-autobot",
		"GIT_COMMITTER_EMAIL=bz-autobot@bazaar.com",
	)

	cmds := [][]string{
		{"git", "add", "pom.xml"},
		{"git", "commit", "-m", fmt.Sprintf("chore: bump platform-sdk to %s", version)},
		{"git", "push", "--set-upstream", "origin", branch},
	}

	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = path
		cmd.Env = env

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("git commit/push failed: %w", err)
		}
	}

	return nil
}

func CreatePullRequest(GITHUB_TOKEN string, repoSlug, branch, version string) (createdPullRequestUrl string, err error) {
	ctx := context.Background()

	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: GITHUB_TOKEN})
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	parts := strings.Split(repoSlug, "/")
	owner := parts[0]
	repo := parts[1]

	pullRequest := &github.NewPullRequest{
		Title: github.String(fmt.Sprintf("chore: bump platform-sdk to %s", version)),
		Head:  github.String(branch),
		Base:  github.String("master"),
		Body:  github.String("Auto-generated bump to platform-sdk v" + version),
	}

	created, _, err := client.PullRequests.Create(ctx, owner, repo, pullRequest)
	
	if err != nil {
		return "", fmt.Errorf("error creating pull request: %w", err)
	}

	return created.GetHTMLURL(), nil
}
