package workers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/utils"
	"time"

	eventstreaming "github.com/oolio-group/pkg/eventstreaming/events"
)

func RewardRevisionUploader(ctx context.Context, event eventstreaming.EventEnvelope) error {

	var rewardEvent models.RewardRuleEvent

	if err := json.Unmarshal([]byte(event.EventData), &rewardEvent); err != nil {
		slog.Error("Could not unmarshal event data", "error", err)
		return err
	}

	now := time.Now().UnixMilli()

	path := fmt.Sprintf("rewards/%s/%s_%d.json", rewardEvent.OrganizationId, rewardEvent.ID, now)
	slog.Info("Uploading rewards to S3", "path", path)
	err := utils.UploadToDataLake(ctx, path, rewardEvent)
	if err != nil {
		slog.Error("error writing rewards to S3", "error", err)
	}

	return nil
}
