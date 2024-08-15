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

func SendEmail(ctx context.Context, workflow workflow, recipient string, payload interface{}) {
	to := map[string]interface{}{
		"email": recipient,
	}
	data := novu.ITriggerPayloadOptions{
		To:      to,
		Payload: payload,
	}
	novuClient.EventApi.Trigger(ctx, string(workflow), data)
}
