package gitops

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// GitHubSearchResult represents the structure of GitHub code search API response
type GitHubSearchResult struct {
	TotalCount int `json:"total_count"`
	Items      []struct {
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
	} `json:"items"`
}

// Excluded repositories you do NOT want to process
var excludedRepos = map[string]struct{}{
	"bazaartechnologies/platform-sdk":     {},
	// Add more repos here as needed
}

// FetchSpringBootRepos returns a deduplicated list of repo full_names
// where platform-sdk is used in a pom.xml file in the bazaartechnologies org
func FetchSpringBootRepos(GITHUB_TOKEN string) ([]string, error) {
	if GITHUB_TOKEN == "" {
		return nil, fmt.Errorf("GITHUB_TOKEN is not set")
	}

	query := "org:bazaartechnologies filename:pom.xml platform-sdk in:file"
	repoSet := make(map[string]struct{})
	perPage := 100

	for page := 1; page <= 10; page++ {
		searchURL := fmt.Sprintf(
			"https://api.github.com/search/code?q=%s&per_page=%d&page=%d",
			url.QueryEscape(query), perPage, page,
		)

		req, err := http.NewRequest("GET", searchURL, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to build request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+GITHUB_TOKEN)
		req.Header.Set("Accept", "application/vnd.github.text-match+json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("GitHub request failed: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response: %w", err)
		}

		if resp.StatusCode >= 300 {
			return nil, fmt.Errorf("GitHub API error [%s]: %s", resp.Status, string(body))
		}

		var result GitHubSearchResult
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}

		if page == 1 {
			fmt.Printf("🔍 Total matching code results: %d\n", result.TotalCount)
		}

		for _, item := range result.Items {
			repoSet[item.Repository.FullName] = struct{}{}
		}

		if len(result.Items) < perPage {
			break
		}
	}

	// Filter and deduplicate
	repos := make([]string, 0, len(repoSet))
	for repo := range repoSet {
		if _, excluded := excludedRepos[repo]; excluded {
			fmt.Printf("⏭️ Skipping excluded repo: %s\n", repo)
			continue
		}
		repos = append(repos, repo)
	}

	return repos, nil
}
