package report

import (
	"fmt"
)

type RepoStatus string

const (
    StatusUpdated RepoStatus = "updated"
    StatusSkipped RepoStatus = "skipped"
    StatusFailed  RepoStatus = "failed"
)

type RepoResult struct {
    RepoName   string
    Status RepoStatus
    Error  string
	PullRequestURL string
}

type RunReport struct {
    Results []RepoResult
}

func (r *RunReport) Add(repoName string, status RepoStatus, err error, prUrl string) {
    result := RepoResult{RepoName: repoName, Status: status, PullRequestURL: prUrl}
    if err != nil {
        result.Error = err.Error()
    }
    r.Results = append(r.Results, result)
}

func (r *RunReport) PrintSummary() {
	for _, r := range r.Results {
		switch r.Status {
		case StatusUpdated:
			fmt.Printf("✅ %s updated successfully\n", r.RepoName)
		case StatusSkipped:
			fmt.Printf("⚠️  %s skipped (branch/PR already exists)\n", r.RepoName)
		case StatusFailed:
			fmt.Printf("❌ %s failed: %s\n", r.RepoName, r.Error)
		}
	}

	println()
}
