package report

type RepoStatus string

const (
    StatusUpdated RepoStatus = "updated"
    StatusSkipped RepoStatus = "skipped"
    StatusFailed  RepoStatus = "failed"
)

type RepoResult struct {
    RepoName   string
    Status RepoStatus
    Error  string // if failed
}

type RunReport struct {
    Results []RepoResult
}

func (r *RunReport) Add(repoName string, status RepoStatus, err error) {
    result := RepoResult{RepoName: repoName, Status: status}
    if err != nil {
        result.Error = err.Error()
    }
    r.Results = append(r.Results, result)
}
