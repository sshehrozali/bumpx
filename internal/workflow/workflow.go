package workflow

import (
    "fmt"
    "log"
    "path/filepath"
	"sync"

    "github.com/bazaartechnologies/sdk-version-bumper/internal/gitops"
    "github.com/bazaartechnologies/sdk-version-bumper/internal/util"
)

func Execute(repoName string, repoUrl string, sdkVersion string, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Println("⏳ Processing:", repoName)
	localPath := filepath.Join("repos", repoName)

	if err := gitops.CloneOrPull(repoUrl, localPath); err != nil {
		log.Printf("❌ Git clone/pull failed for %s: %v", repoName, err)
		return
	}

	log.Printf("> ✅ %s repo cloned!", repoName)

	branch := "platform-sdk-auto-bump-" + sdkVersion

	exists, err := gitops.BranchExistsRemote(localPath, branch)

	if (err != nil) {
		log.Printf("> ❌ Error while checking branch on remote origin for %s: %v", repoName, err)
		return
	}

	if exists {
		log.Printf("> ⚠️ Branch %s already exists on remote origin for %s. Skipping...", branch, repoName)
		return
	}

	if err := gitops.CreateBranch(localPath, branch); err != nil {
		log.Printf("> ❌ Branch creation failed: %v", err)
		return
	}

	log.Printf("> ✅ %s branch created in repo %s", branch, repoName)

	pomPath := filepath.Join(localPath, "pom.xml")
	if err := util.UpdateSDKVersion(pomPath, "com.bazaar.api", "platform-sdk", sdkVersion); err != nil {
		log.Printf("> ❌ POM update failed: %v", err)
		return
	}

	log.Printf("> ✅ POM file updated with platform-sdk version: %s", sdkVersion)

	if err := gitops.CommitAndPush(localPath, branch, sdkVersion); err != nil {
		log.Printf("> ❌ Git commit/push failed for %s: %v", repoName, err)
		return
	}

	log.Printf("> ✅ Commit pushed...")

	if err := gitops.CreatePullRequest(repoUrl, branch, sdkVersion); err != nil {
		log.Printf("> ❌ GitHub PR creation failed: %v", err)
		return
	}

	log.Printf("> 🏁 Github PR created!")
	println()

}