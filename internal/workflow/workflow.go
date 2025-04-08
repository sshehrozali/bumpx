package workflow

import (
    "fmt"
    "log"
    "path/filepath"
    "os"
	"sync"

    "github.com/bazaartechnologies/sdk-version-bumper/internal/gitops"
    "github.com/bazaartechnologies/sdk-version-bumper/internal/util"
)

func Execute(repoName string, repoUrl string, sdkVersion string, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Println("⏳ Processing:", repoName)
	localPath := filepath.Join("repos", repoName)

	if err := gitops.CloneOrPull(repoUrl, localPath); err != nil {
		log.Fatalf("❌ Git clone/pull failed for %s: %v", repoName, err)
	}

	log.Printf("> ✅ %s repo cloned!", repoName)

	branch := "platform-sdk-auto-bump-" + sdkVersion
	if err := gitops.CreateBranch(localPath, branch); err != nil {
		log.Fatalf("❌ Branch creation failed: %v", err)
	}

	log.Printf("> ✅ %s branch created in repo %s", branch, repoName)

	pomPath := filepath.Join(localPath, "pom.xml")
	if err := util.UpdateSDKVersion(pomPath, "com.bazaar.api", "platform-sdk", sdkVersion); err != nil {
		log.Fatalf("❌ POM update failed: %v", err)
	}

	log.Printf("> ✅ POM file updated with platform-sdk version: %s", sdkVersion)

	if err := gitops.CommitAndPush(localPath, branch, sdkVersion); err != nil {
		log.Fatalf("❌ Git commit/push failed: %v", err)
	}

	log.Printf("> ✅ Commit pushed...")

	if err := gitops.CreatePullRequest(repoUrl, branch, sdkVersion); err != nil {
		log.Fatalf("❌ GitHub PR creation failed: %v", err)
	}

	log.Printf("> 🏁 Github PR created!")

	if err := os.RemoveAll(localPath); err != nil {
		log.Printf("⚠️ Failed to delete %s: %v", localPath, err)
	} else {
		log.Printf("🧹 Cleaned up local repo for %s", repoName)
	}

	println()
}