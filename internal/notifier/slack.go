package notifier

import (
    "bytes"
    "encoding/json"
    "net/http"
)

func SendSlackNotification(webhookURL string, message string) error {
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