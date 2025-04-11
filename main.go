package main

import (
	"flag"
	"log"
	"os"
	"sync"
    "fmt"

	"github.com/bazaartechnologies/sdk-version-bumper/internal/notifier"
	"github.com/bazaartechnologies/sdk-version-bumper/internal/report"
	"github.com/bazaartechnologies/sdk-version-bumper/internal/util"
	"github.com/bazaartechnologies/sdk-version-bumper/internal/workflow"
)

var repos = map[string]string{
    // "bazaar-document-service": "bazaartechnologies/bazaar-document-service",
    // "bazaar-identity-service": "bazaartechnologies/bazaar-identity-service",
    // "bazaar-notification-service": "bazaartechnologies/bazaar-notification",
    // "bazaar-order-service": "bazaartechnologies/bazaar-order-service",
    // "bazaar-promo-service": "bazaartechnologies/bazaar-promo",
    // "payments-aggregator": "bazaartechnologies/payments-aggregator",
    // "customer-campaign-service": "bazaartechnologies/customer-campaign-service",
    // "bazaar-payments-transaction": "bazaartechnologies/bazaar-payments-transaction",
    // "khata-service": "bazaartechnologies/khata-service",
    // "bazaar-game-service": "bazaartechnologies/bazaar-game-service",
    // "bazaar-deposit-service": "bazaartechnologies/bazaar-deposit-service",
    // "procurement-service": "bazaartechnologies/procurement-service",
    // "care-reporting-service": "bazaartechnologies/care-reporting-service",
    // "bazaar-inventory-service": "bazaartechnologies/bazaar-inventory-service",
    // "inventory-ledger": "bazaartechnologies/inventory-ledger",
    // "bazaar-lending-service": "bazaartechnologies/bazaar-lending-service",
    // "bazaar-recommendation-service": "bazaartechnologies/bazaar-recommendation-service",
    // "bazaar-customer-app-bff": "bazaartechnologies/bazaar-customer-app-bff",
    // "bazaar-fulfilment-service": "bazaartechnologies/bazaar-fulfilment-service",
    // "care-aggregator-service": "bazaartechnologies/care-aggregator-service",
    // "invoice-service": "bazaartechnologies/invoice-service",
    // "inventory-audit": "bazaartechnologies/inventory-audit",
    // "journey-service": "bazaartechnologies/journey-service",
    "warehouse-operations-service": "bazaartechnologies/warehouse-operations-service",
}

func main() {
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

    // Declared waitgroup and report
    var wg sync.WaitGroup
    var report report.RunReport
    
    for repoName, repoUrl := range repos {
        wg.Add(1)

        go workflow.Execute(repoName, repoUrl, *sdkVersion, &wg, &report)
        println()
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
    err := notifier.SendSlackNotification(slackMessage, *mode)

    close(done) // stop loading spinner

    if err != nil {
        log.Printf("⚠️ Failed to send Slack message: %v\n\n", err)
    }
}
