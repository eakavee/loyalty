package workers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"oolio/loyalty-management-service/models"
	oomResponse "oolio/loyalty-management-service/models/res"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/services"
	"oolio/loyalty-management-service/utils"
	"time"

	eventstreaming "github.com/oolio-group/pkg/eventstreaming/events"
)

func DataLakeWorker(ctx context.Context, event eventstreaming.EventEnvelope) error {
	var orderEvent models.OrderEvent

	if err := json.Unmarshal([]byte(event.EventData), &orderEvent); err != nil {
		slog.Error("Could not unmarshal event data", "error", err)
		return err
	}

	slog.Info("Processing data lake order event", slog.Any("details", orderEvent))

	orgId := orderEvent.OrganizationId

	locations, err := services.GetLocations(orgId)
	if err != nil {
		slog.Error("Error fetching locations", "error", err)
		return err
	}
	locationMap := utils.MapBy(*locations, func(element oomResponse.Data) string { return element.PosLocationId })
	var storeName string
	if store, found := locationMap[orderEvent.StoreId]; found {
		storeName = store.Name
	}

	totalSalesInDollars := utils.CentsToDollars(orderEvent.TotalSales)
	var totalRedemptionCount int32 = 0
	var totalRedemptionValue int32 = 0
	var redemptions []models.RedemptionEvent

	for _, reward := range orderEvent.Loyalty.RedeemedRewards {
		rewardDetails, _ := repositories.GetRewardRuleRepository().GetRewardRuleById(ctx, orderEvent.OrganizationId, reward.RewardId)

		if rewardDetails == nil {
			slog.Error("Failed to get reward details", "rewardId", reward.RewardId)
			return errors.New("rewardDetails is nil")
		}

		totalRedemptionCount += int32(reward.Quantity)

		points := int32(0)
		if rewardDetails.PointsRequired != nil {
			points = *rewardDetails.PointsRequired
		}
		totalPointsRedeemed := points * int32(reward.Quantity)

		payloadMap, ok := rewardDetails.Payload.(map[string]interface{})
		if !ok {
			return fmt.Errorf("payload is not a map")
		}

		discountAmount, ok := payloadMap["discountAmount"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("invalid discountAmount format")
		}

		amount, ok := discountAmount["amount"].(float64)
		if !ok {
			return fmt.Errorf("invalid amount format")
		}

		discountType, ok := discountAmount["type"].(string)
		if !ok {
			return fmt.Errorf("invalid type format")
		}

		var redemptionValue int32 = 0
		if surcount, found := utils.FindSurcountById(orderEvent.Surcounts, reward.RewardId); found {
			redemptionValue = -surcount.Value
			totalRedemptionValue -= surcount.Value
		}

		var (
			maximumDiscount int32
			eventType       string
		)
		if rewardDetails.MaximumDiscount != nil {
			maximumDiscount = int32(*rewardDetails.MaximumDiscount)
		}
		if rewardDetails.EventType != nil {
			eventType = string(*rewardDetails.EventType)
		}

		redemptionEvent := models.RedemptionEvent{
			OrderId:              orderEvent.OrderId,
			OrganizationId:       orderEvent.OrganizationId,
			StoreId:              orderEvent.StoreId,
			StoreName:            storeName,
			MemberId:             orderEvent.Loyalty.MemberId,
			Quantity:             int32(reward.Quantity),
			RewardName:           rewardDetails.Name,
			RewardId:             reward.RewardId,
			TotalPointsRedeemed:  totalPointsRedeemed,
			TotalSales:           totalSalesInDollars,
			RedemptionValue:      redemptionValue / int32(reward.Quantity),
			TotalRedemptionValue: redemptionValue,
			PointsRequired:       points,
			MaximumDiscount:      maximumDiscount,
			DiscountAmount:       float32(amount),
			DiscountAmountType:   discountType,
			RewardType:           rewardDetails.RewardType,
			CreatedAt:            orderEvent.CreatedAt,
			UpdatedAt:            orderEvent.UpdatedAt,
			EventType:            eventType,
		}

		redemptions = append(redemptions, redemptionEvent)
	}

	// Create combined event
	combinedEvent := models.CombinedEvent{
		// Order event fields
		OrderId:         orderEvent.OrderId,
		StoreId:         orderEvent.StoreId,
		StoreName:       storeName,
		OrganizationId:  orderEvent.OrganizationId,
		MemberId:        orderEvent.MemberId,
		MemberName:      orderEvent.MemberName,
		MemberEmail:     orderEvent.MemberEmail,
		MemberPhone:     orderEvent.MemberPhone,
		CreatedAt:       orderEvent.CreatedAt,
		StartingPoints:  orderEvent.StartingPoints,
		RedeemedPoints:  orderEvent.RedeemedPoints,
		EarnedPoints:    orderEvent.EarnedPoints,
		RemainingPoints: orderEvent.RemainingPoints,
		TotalSales:      totalSalesInDollars,
		Source:          orderEvent.Source,
		Partner:         orderEvent.Partner,
		UpdatedAt:       orderEvent.UpdatedAt,
		AcceptedAt:      orderEvent.AcceptedAt,
		DueAt:           orderEvent.DueAt,
		Type:            orderEvent.Type,

		// Aggregated fields
		TotalRedemptionCount: totalRedemptionCount,
		TotalRedemptionValue: totalRedemptionValue,

		// Events
		Redemptions:     redemptions,
		UnlockedRewards: orderEvent.UnlockedRewards,
	}

	now := time.Now()
	storePath := orderEvent.StoreId
	if len(storePath) == 0 {
		storePath = "common"
	}
	objId := orderEvent.OrderId
	if len(objId) == 0 {
		objId = fmt.Sprintf("%s_%d", orderEvent.MemberId, now.UnixMilli())
	}
	path := fmt.Sprintf("raw_transactions/%s/%s/%d/%02d/%02d/%s.json",
		orderEvent.OrganizationId,
		storePath,
		now.Year(),
		now.Month(),
		now.Day(),
		objId)
	slog.Info("Uploading combined event to S3", "path", path)
	if err := utils.UploadToDataLake(ctx, path, combinedEvent); err != nil {
		slog.Error("error writing combined event to S3", "error", err)
		return err
	}

	slog.Info("Successfully processed and stored order event",
		slog.Any("combinedEvent", combinedEvent),
	)
	return nil
}
