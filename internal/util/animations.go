package util

import (
    "fmt"
    "time"
)

func StartSpinner(done chan struct{}) {
    spinner := []rune{'|', '/', '-', '\\'}
    i := 0
    for {
        select {
        case <-done:
            fmt.Print("\r✅ Slack notification sent!         \n\n")
            return
        default:
            fmt.Printf("\r📡 Sending Slack notification... %c", spinner[i%len(spinner)])
            time.Sleep(100 * time.Millisecond)
            i++
        }
    }
}
