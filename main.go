package main

import (
    "flag"
    "log"
    "sync"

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
        log.Fatal("Please provide --version")
    }

    var wg sync.WaitGroup

    for repoName, repoUrl := range repos {
        wg.Add(1)

        go workflow.Execute(repoName, repoUrl, *sdkVersion, &wg)
        println()
    }

    wg.Wait()

    println()
    log.Println("🎉 All repositories processed.")
}
