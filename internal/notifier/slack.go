package notifier

import (
    "bytes"
    "encoding/json"
    "net/http"
	"strings"
	"fmt"

    "github.com/bazaartechnologies/sdk-version-bumper/internal/report"
)

func SendSlackNotification(message string, mode string) error {
    var webhookURL string

    switch mode {
    case "dev":
        // internal-tools-alerts channel
        webhookURL = "https://hooks.slack.com/services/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"
    
    case "live":
        // dev-platform channel
        webhookURL = "https://hooks.slack.com/services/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"
    }


    payload := map[string]string{"text": message}
    b, _ := json.Marshal(payload)

    req, _ := http.NewRequest("POST", webhookURL, bytes.NewBuffer(b))
    req.Header.Set("Content-Type", "application/json")

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    return nil
}

func FormatSlackMessage(version string, results []report.RepoResult) string {
    var updated, skipped, failed []string

    for _, r := range results {
        switch r.Status {
        case report.StatusUpdated:
            updated = append(updated, "- "+r.RepoName)
        case report.StatusSkipped:
            skipped = append(skipped, "- "+r.RepoName)
        case report.StatusFailed:
            failed = append(failed, "- "+r.RepoName+" ("+r.Error+")")
        }
    }

    msg := "📦 *Platform SDK Version Bump Report* (`v" + version + "`)\n\n"

    if len(updated) > 0 {
			msg += "✅ *Updated:*\n"
			for _, r := range results {
				if r.Status == report.StatusUpdated {
					if r.PullRequestURL != "" {
						msg += fmt.Sprintf("- <%s|%s>\n", r.PullRequestURL, r.RepoName)
					} else {
						msg += "- " + r.RepoName + "\n"
					}
				}
			}
			
			msg += "\n"		
    }

    if len(skipped) > 0 {
        msg += "⚠️ *Skipped (PR already exists!):*\n" + strings.Join(skipped, "\n") + "\n\n"
    }

    if len(failed) > 0 {
        msg += "❌ *Failed:*\n" + strings.Join(failed, "\n") + "\n\n"
    }

    msg += "\n<!subteam^S02CYCRKBCL>"


    return msg
}