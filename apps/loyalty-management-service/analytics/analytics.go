package analytics

import (
	"fmt"
	"oolio/loyalty-management-service/models"
	"os"
	"sync"
	"time"

	"github.com/posthog/posthog-go"
)

const (
	EVENT_VIEW_REWARD_SUMMARY    = "view_reward_summary"
	EVENT_ENROLL_TO_LOYALTY      = "enroll_to_loyalty"
	EVENT_UPDATE_MEMBER          = "update_member_event"
	EVENT_DAILY_ACTIVITY         = "daily_activity"
	EVENT_APPLE_WALLET_DOWNLOAD  = "apple_wallet_download"
	EVENT_APPLE_WALLET_REMOVED   = "apple_wallet_removed"
	EVENT_GOOGLE_WALLET_DOWNLOAD = "google_wallet_download"
	EVENT_GOOGLE_WALLET_REMOVED  = "google_wallet_removed"
)

var (
	client  posthog.Client
	once    sync.Once
	initErr error
)

type AnalyticsService struct {
	client posthog.Client
}

func NewAnalyticsService() (*AnalyticsService, error) {
	client, err := GetClient()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize analytics client: %w", err)
	}

	return &AnalyticsService{
		client: client,
	}, nil
}

func (s *AnalyticsService) TrackEvent(memberOrMemberId interface{}, eventName, orgId string, properties map[string]interface{}) error {
	var memberId string

	if properties == nil {
		properties = make(map[string]interface{})
	}

	switch v := memberOrMemberId.(type) {
	case *models.Member:
		if v == nil {
			return nil
		}

		memberId = v.ID
		properties["$set_once"] = map[string]interface{}{
			"memberId":   v.ID,
			"org":        orgId,
			"memberCode": v.Code,
		}
		properties["$set"] = map[string]interface{}{
			"email":           v.Email,
			"isLoyaltyMember": v.Enrolled,
			"birthday":        v.DOB,
			"name":            v.FirstName + " " + v.LastName,
		}
	case string:
		if v == "" {
			return nil
		}
		memberId = v
		properties["$set_once"] = map[string]interface{}{
			"memberId": v,
			"org":      orgId,
		}
	default:
		return fmt.Errorf("invalid member type: expected *models.Member or string, got %T", memberOrMemberId)
	}

	properties["org"] = orgId
	if _, exists := properties["timestamp"]; !exists {
		properties["timestamp"] = time.Now().UnixMilli()
	}

	return s.client.Enqueue(posthog.Capture{
		DistinctId: memberId,
		Event:      eventName,
		Properties: properties,
	})
}

func InitPostHog() error {
	once.Do(func() {
		apiKey := os.Getenv("POSTHOG_API_KEY")
		client, initErr = posthog.NewWithConfig(
			apiKey,
			posthog.Config{
				Endpoint: "https://us.i.posthog.com",
			},
		)
	})
	return initErr
}

func GetClient() (posthog.Client, error) {
	if client == nil {
		return nil, fmt.Errorf("PostHog client not initialized")
	}
	return client, nil
}

func Close() error {
	if client != nil {
		return client.Close()
	}
	return nil
}
