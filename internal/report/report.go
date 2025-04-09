package report

type RepoStatus string

const (
    StatusUpdated RepoStatus = "updated"
    StatusSkipped RepoStatus = "skipped"
    StatusFailed  RepoStatus = "failed"
)

type RepoResult struct {
    Name   string
    Status RepoStatus
    Error  string // if failed
}

type RunReport struct {
    Results []RepoResult
}

func (r *RunReport) Add(name string, status RepoStatus, err error) {
    result := RepoResult{Name: name, Status: status}
    if err != nil {
        result.Error = err.Error()
    }
    r.Results = append(r.Results, result)
}
