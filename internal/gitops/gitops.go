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
	// TODO: replace with bz-autobot token
	// token := os.Getenv("GITHUB_TOKEN")
	// if token == "" {
	// 	return fmt.Errorf("GITHUB_TOKEN is not set")
	// }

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

func CommitAndPush(path, branch, version string) error {
	cmds := [][]string{
		{"git", "add", "pom.xml"},
		{"git", "commit", "-m", fmt.Sprintf("chore: bump platform-sdk to %s", version)},
		{"git", "push", "--set-upstream", "origin", branch},
	}
	for _, cmd := range cmds {
		c := exec.Command(cmd[0], cmd[1:]...)
		c.Dir = path

		if err := c.Run(); err != nil {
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
