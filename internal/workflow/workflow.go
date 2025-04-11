package workflow

import (
	"log"
	"path/filepath"
	"sync"

	"github.com/bazaartechnologies/sdk-version-bumper/internal/gitops"
	"github.com/bazaartechnologies/sdk-version-bumper/internal/report"
	"github.com/bazaartechnologies/sdk-version-bumper/internal/util"
)

func Execute(GITHUB_TOKEN string, repoName string, repoUrl string, sdkVersion string, reportWriter *report.RunReport, wg *sync.WaitGroup) {
	defer wg.Done()

	localPath := filepath.Join("repos", repoName)

	if err := gitops.CloneOrPull(repoName, repoUrl, localPath, GITHUB_TOKEN); err != nil {
		log.Printf("❌ Git clone/pull failed for %s: %v", repoName, err)
		reportWriter.Add(repoName, report.StatusFailed, err, "")
		return
	}

	log.Printf("> ✅ %s repo cloned!", repoName)

	branch := "platform-sdk-auto-bump-" + sdkVersion

	exists, err := gitops.BranchExistsRemote(localPath, branch)

	if err != nil {
		log.Printf("> ❌ Error while checking branch on remote origin for %s: %v", repoName, err)
		reportWriter.Add(repoName, report.StatusFailed, err, "")
		return
	}

	if exists {
		log.Printf("> ⚠️ Branch %s already exists on remote origin for %s. Skipping...", branch, repoName)
		reportWriter.Add(repoName, report.StatusSkipped, nil, "")
		return
	}

	if err := gitops.CreateBranch(localPath, branch); err != nil {
		log.Printf("> ❌ Branch creation failed: %v", err)
		reportWriter.Add(repoName, report.StatusFailed, err, "")
		return
	}

	log.Printf("> ✅ %s branch created in repo %s", branch, repoName)

	pomPath := filepath.Join(localPath, "pom.xml")
	if err := util.UpdateSDKVersion(pomPath, "com.bazaar.api", "platform-sdk", sdkVersion); err != nil {
		log.Printf("> ❌ POM update failed: %v", err)
		reportWriter.Add(repoName, report.StatusFailed, err, "")
		return
	}

	log.Printf("> ✅ POM file updated with platform-sdk version: %s", sdkVersion)

	if err := gitops.CommitAndPush(localPath, repoUrl, branch, sdkVersion, GITHUB_TOKEN); err != nil {
		log.Printf("> ❌ Git commit/push failed for %s: %v", repoName, err)
		reportWriter.Add(repoName, report.StatusFailed, err, "")
		return
	}

	log.Printf("> ✅ Commit pushed...")

	pullRequestUrl, err := gitops.CreatePullRequest(GITHUB_TOKEN, repoUrl, branch, sdkVersion)

	if err != nil {
		log.Printf("> ❌ GitHub PR creation failed: %v", err)
		reportWriter.Add(repoName, report.StatusFailed, err, "")
		return
	}

	log.Printf("> 🏁 Github PR created for %s!", repoName)
	reportWriter.Add(repoName, report.StatusUpdated, nil, pullRequestUrl)
	println()
}
