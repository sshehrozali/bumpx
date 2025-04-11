package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/bazaartechnologies/sdk-version-bumper/internal/gitops"
	"github.com/bazaartechnologies/sdk-version-bumper/internal/notifier"
	"github.com/bazaartechnologies/sdk-version-bumper/internal/report"
	"github.com/bazaartechnologies/sdk-version-bumper/internal/util"
	"github.com/bazaartechnologies/sdk-version-bumper/internal/workflow"
)

func main() {
	BZ_AUTOBOT_GITHUB_TOKEN := "REMOVED"

	sdkVersion := flag.String("version", "", "New SDK version to apply (e.g. 1.4.3)")
	mode := flag.String("mode", "dev", "Mode to run in: dev or live")

	flag.Parse()

	if *sdkVersion == "" {
		fmt.Println("❌ Please provide --version")
		os.Exit(1)
	}

	if *mode != "dev" && *mode != "live" {
		fmt.Println("❌ Invalid --mode (must be 'dev' or 'live')")
		os.Exit(1)
	}

	log.Printf("👉 Running in mode: %s with SDK version: %s\n", *mode, *sdkVersion)

	repos, err := gitops.FetchSpringBootRepos(BZ_AUTOBOT_GITHUB_TOKEN)
	if err != nil {
		log.Fatalf("❌ Failed to fetch Spring Boot repos: %v", err)
	}

	fmt.Println("📦 Repositories to be processed:")
	for i, fullName := range repos {
		fmt.Printf("%2d. %s\n", i+1, fullName)
	}
	fmt.Println()

	// Prompt user to continue
	var confirm string
	fmt.Print("❓ Do you want to continue bumping versions? (y/n): ")
	fmt.Scanln(&confirm)

	if confirm != "y" && confirm != "Y" {
		fmt.Println("❌ Operation cancelled by user.")
		os.Exit(0)
	}

	// Declared waitgroup and report
	var wg sync.WaitGroup
	var report report.RunReport

	for i, repoUrl := range repos {

		if i >= 5 {
			break
		}

		parts := strings.Split(repoUrl, "/")
		repoName := parts[len(parts)-1]

		wg.Add(1)

		go workflow.Execute(BZ_AUTOBOT_GITHUB_TOKEN, repoName, repoUrl, *sdkVersion, &report, &wg)
	}

	// Block main() thread until all goroutines finishes
	wg.Wait()

	// Clear cloned repo locally
	if err := os.RemoveAll("repos"); err != nil {
		log.Printf("> ⚠️ Failed to delete repos folder: %v", err)
	}

	println()
	log.Print("> 🧹 Cleaned up local repos cache")

	println()
	log.Println("> 🎉 All repositories processed.")

	log.Println("> 📊 Summary of the run:")

	println()
	report.PrintSummary()

	// format slack message
	slackMessage := notifier.FormatSlackMessage(*sdkVersion, report.Results)

	done := make(chan struct{}) // start loading spinner
	go util.StartSpinner(done)

	// POST slack message
	slackErr := notifier.SendSlackNotification(slackMessage, *mode)

	close(done) // stop loading spinner

	if slackErr != nil {
		log.Printf("⚠️ Failed to send Slack message: %v\n\n", err)
	}
}
