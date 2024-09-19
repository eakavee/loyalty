package notifications

import (
	"context"
	"os"

	novu "github.com/novuhq/go-novu/lib"
)

var novuClient novu.APIClient

func init() {
	API_KEY := os.Getenv("NOVU_SECRET_KEY")
	novuClient = *novu.NewAPIClient(API_KEY, &novu.Config{})
}

func TriggerNovuWorkflow(ctx context.Context, workflow workflow, recipientId string, recipientEmail string, recipientPhone string, payload interface{}) error {
	to := map[string]interface{}{
		"subscriberId": recipientId,
	}

	if len(recipientEmail) > 0 {
		to["email"] = recipientEmail
	}
	if len(recipientPhone) > 0 {
		to["phone"] = recipientPhone
	}

	data := novu.ITriggerPayloadOptions{
		To:      to,
		Payload: payload,
	}
	_, err := novuClient.EventApi.Trigger(ctx, string(workflow), data)
	if err != nil {
		return err
	}
	return nil
}
