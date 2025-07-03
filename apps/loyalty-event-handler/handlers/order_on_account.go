package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"oolio/loyalty-event-handler/constants"
	"oolio/loyalty-event-handler/models"
	"os"
)

func OrderOnAccountHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Error("Error reading order payload", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	var data models.Event[models.OrderWithTransaction]
	if err := json.Unmarshal(body, &data); err != nil {
		slog.Error("Error decoding order payload", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	order := data.Data

	found := false
	for _, txn := range order.Transactions {
		if txn.Method == constants.PAYMENT_TYPE_ON_ACCOUNT {
			found = true
			break
		}
	}
	if !found {
		slog.Info("Order not on account")
		w.WriteHeader(http.StatusAccepted)
		return
	}

	slog.Info(fmt.Sprintf("Handling order \"%s\" of status \"%s\"", order.Id, order.Status))
	if order.Loyalty == nil || order.Loyalty.MemberId == "" {
		slog.Info(fmt.Sprintf("Order \"%s\" does not have loyalty enabled, skipping", order.Id))
		w.WriteHeader(http.StatusAccepted)
		return
	}

	slog.Info(fmt.Sprintf("Event found for member of ID \"%s\", forwarding to loyalty processor", order.Loyalty.MemberId))
	var rawOrder models.Event[map[string]any]
	if err := json.Unmarshal(body, &rawOrder); err != nil {
		slog.Error("Failed to extract raw order data: ", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	b := new(bytes.Buffer)
	if err := json.NewEncoder(b).Encode(rawOrder.Data); err != nil {
		slog.Error("Failed to convert raw order to buffer: ", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	resp, err := http.Post(
		buildUrlOnAccount(order.Loyalty.MemberId),
		"application/json", b)

	if err != nil {
		slog.Error("Error requesting to Loyalty: ", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// forward loyalty status to attempt retries if needed
	// Eg. if the loyalty API responses 500 status, retries will be attempted by Svix
	// if 200 is received. The transaction is succeeded
	w.WriteHeader(resp.StatusCode)
}

func buildUrlOnAccount(memberId string) string {
	url, _ := url.JoinPath(os.Getenv("LOYALTY_SERVICE_HOST"), fmt.Sprintf("/events/members/%s/order-on-account", memberId))
	return url
}
