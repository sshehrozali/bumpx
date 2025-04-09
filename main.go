package main

import (
    "flag"
    "log"
    "sync"
    "os"

    "github.com/bazaartechnologies/sdk-version-bumper/internal/workflow"
)

var repos = map[string]string{
    "bazaar-document-service": "bazaartechnologies/bazaar-document-service",
    "bazaar-identity-service": "bazaartechnologies/bazaar-identity-service",
    // "bazaar-notification-service": "bazaartechnologies/bazaar-notification-service",
}

func main() {
    sdkVersion := flag.String("version", "", "New SDK version to apply (e.g. 1.4.3)")
    flag.Parse()

    if *sdkVersion == "" {
        log.Printf("Please provide --version")
        os.Exit(1)
    }

    var wg sync.WaitGroup

    for repoName, repoUrl := range repos {
        wg.Add(1)

        go workflow.Execute(repoName, repoUrl, *sdkVersion, &wg)
        println()
    }

    wg.Wait()

    if err := os.RemoveAll("repos"); err != nil {
        log.Printf("> ⚠️ Failed to delete repos folder: %v", err)
    }

    println()
    log.Print("> 🧹 Cleaned up local repos cache")

    println()
    log.Println("> 🎉 All repositories processed.")
}
