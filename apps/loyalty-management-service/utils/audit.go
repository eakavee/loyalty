package utils

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/oolio-group/dynago"
)

type BaseAuditEntry struct {
	PK        string `json:"pk"`
	SK        string `json:"sk"`
	LogType   string `json:"logType"`
	Timestamp int64  `json:"timestamp"`
	TTL       int64  `json:"ttl"`
}

type WebhookAuditData struct {
	WebhookPayload interface{} `json:"webhookPayload"`
	LoyaltyRules   interface{} `json:"loyaltyRules"`
	Outcome        interface{} `json:"outcome"`
}

// WebhookAuditEventLog is the specific log entry for webhook events
type WebhookAuditEventLog struct {
	BaseAuditEntry
	EventID string           `json:"eventId"`
	OrgID   string           `json:"orgId"`
	OrderID string           `json:"orderId"`
	Data    WebhookAuditData `json:"data"`
}

var dbAuditClient *dynago.Client

func init() {
	var err error
	tableName := os.Getenv("DYNAMODB_TABLE")
	if tableName == "" {
		slog.Warn("DYNAMODB_TABLE environment variable is not set. Audit logging will be disabled.")
		return
	}
	dbAuditClient, err = dynago.NewClient(context.Background(), dynago.ClientOptions{
		TableName:        tableName,
		Region:           os.Getenv("AWS_REGION"),
		PartitionKeyName: "pk",
		SortKeyName:      "sk",
	})
	if err != nil {
		slog.Error("Failed to initialize DynamoDB client for audit logging", "error", err, "tableName", tableName)
		dbAuditClient = nil
	} else {
		slog.Info("DynamoDB client for audit logging initialized successfully", "tableName", tableName)
	}
}

func AuditWebhookEvent(ctx context.Context, logType string, orgId string, orderId string, webhookPayload interface{}, loyaltyRules interface{}, outcome interface{}) error {
	if dbAuditClient == nil {
		slog.Warn("Webhook event auditing is disabled as DynamoDB client for audit logging is not initialized.")
		return nil
	}

	eventId := uuid.New().String()
	now := time.Now()
	ttl := now.AddDate(0, 6, 0).Unix()

	logEntry := WebhookAuditEventLog{
		BaseAuditEntry: BaseAuditEntry{
			PK:        fmt.Sprintf("orgs#%s#audits", orgId),
			SK:        fmt.Sprintf("order#%s#events#%s", orderId, eventId),
			LogType:   "WebhookEvent",
			Timestamp: now.Unix(),
			TTL:       ttl,
		},
		EventID: eventId,
		OrgID:   orgId,
		OrderID: orderId,
		Data: WebhookAuditData{
			WebhookPayload: webhookPayload,
			LoyaltyRules:   loyaltyRules,
			Outcome:        outcome,
		},
	}

	err := dbAuditClient.PutItem(ctx, dynago.StringValue(logEntry.PK), dynago.StringValue(logEntry.SK), logEntry)
	if err != nil {
		slog.Error("Failed to save webhook audit event to DynamoDB", "error", err, "orgId", orgId, "orderId", orderId, "eventId", eventId)
		return fmt.Errorf("failed to save webhook audit event: %w", err)
	}

	slog.Info("Successfully saved webhook audit event", "orgId", orgId, "orderId", orderId, "eventId", eventId, "PK", logEntry.PK, "SK", logEntry.SK)
	return nil
}
