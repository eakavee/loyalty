package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"time"
)

type SmsBody struct {
	Messages []MessageData `json:"messages"`
}
type MessageData struct {
	SourceNumber      string `json:"source_number"`
	DestinationNumber string `json:"destination_number"`
	Content           string `json:"content"`
	Format            string `json:"format"`
}

func SendSMS(body SmsBody) ([]byte, error) {
	url := os.Getenv("SINCH_API_URL")
	url += "/v1/messages"
	token := os.Getenv("SINCH_SMS_API_ACCESS_TOKEN")
	ctx := context.Background()
	reqData, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(reqData))
	if err != nil {
		return nil, err
	}
	req = req.WithContext(ctx)
	req.Header.Set("Authorization", "Basic "+token)
	req.Header.Set("Content-type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	responseData, err := io.ReadAll(res.Body)

	if res.StatusCode != http.StatusAccepted {
		return nil, errors.New(string(responseData))
	}

	return responseData, err
}
