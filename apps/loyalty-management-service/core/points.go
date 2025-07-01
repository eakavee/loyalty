package core

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"math"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/utils"
	"slices"
)

var deductibleCategories = map[string]bool{
	string(constants.PAYMENT_SURCHARGE): true,
	string(constants.SERVICE_FEE):       true,
}

func CalculatePointsForOrder(ctx context.Context, orgId string, order models.Order) (int32, error) {
	earningRulesRepo := repositories.GetEarningRuleRepository()
	allRules, err := earningRulesRepo.GetAllEarningRules(ctx, orgId, order.PosLocationId)
	if err != nil {
		return 0, err
	}

	var points int32 = 0
	for _, rule := range allRules {
		if !slices.Contains(rule.Locations, order.PosLocationId) {
			// if rule does not apply to this location, skip
			continue
		}

		untypedPayload, payloadValErr, err := utils.TransformPayload(rule.EarnBy, rule.Payload)
		if err != nil {
			log.Println("Error processing payload", err)
			continue
		}
		if payloadValErr != nil {
			log.Println("Invalid Payload", payloadValErr)
			continue
		}

		switch rule.EarnBy {
		case constants.AMOUNT_SPENT:
			payload := untypedPayload.(inputs.AmountSpent)
			var earnableValue float64 = 0
			netTotal := order.TotalAfterSurcounts
			for _, surcount := range order.Surcounts {
				if deductibleCategories[surcount.Category] {
					netTotal = netTotal - float32(surcount.Value)
				}
			}
			netTotal = netTotal - float32(order.Tip)

			if payload.IncludeTaxInAmountSpent {
				earnableValue = utils.CentsToDollars(float64(netTotal))
			} else {
				// exclude tax value from total points
				var totalTax float64 = 0
				for _, tax := range order.Taxes {
					totalTax += float64(tax.Value)
				}
				earnableValue = utils.CentsToDollars(float64(netTotal) - totalTax)
			}

			points += int32(math.Floor((earnableValue / float64(payload.AmountSpent)) * float64(*rule.PointsEarned)))

		case constants.PRODUCT_PURCHASE:
			payload := untypedPayload.(inputs.ApplicableItem)
			productMaps := make(map[string]inputs.EarnableItem)
			for _, product := range payload.ApplicableItems {
				productMaps[product.RefId] = product
			}
			// iterate thru all the item to find matching ones
			for _, item := range order.Items {
				var itemIds []string

				itemIds = append(itemIds, item.PosId)

				for _, includedItem := range item.IncludedItems {
					itemIds = append(itemIds, includedItem.PosId)
				}

				matched, found := utils.FindFirstMatch(itemIds, productMaps)
				if found && matched.Type == constants.PRODUCT {
					if matched.PointsEarned != nil {
						points += int32(*matched.PointsEarned) * int32(item.Quantity)
					} else {
						points += int32(*rule.PointsEarned) * int32(item.Quantity)
					}
				}
				// item does not match with any earnable product
			}
		case constants.CATEGORY_PURCHASE:
			// TODO: handle category purchase
			// payload := untypedPayload.(inputs.ApplicableItem)
		}
	}

	return points, nil
}

func CalculateEarningDetailsForOrder(ctx context.Context, orgId string, order models.Order) (int32, []models.EarningDetail, error) {
	earningRulesRepo := repositories.GetEarningRuleRepository()
	allRules, err := earningRulesRepo.GetAllEarningRules(ctx, orgId, order.PosLocationId)
	if err != nil {
		return 0, nil, err
	}

	var earningDetails = []models.EarningDetail{}
	var points int32 = 0
	for _, rule := range allRules {
		var rulePoints int32 = 0
		var earningItems = []models.LoyaltyEarningItem{}
		if !slices.Contains(rule.Locations, order.PosLocationId) {
			// if rule does not apply to this location, skip
			continue
		}

		untypedPayload, payloadValErr, err := utils.TransformPayload(rule.EarnBy, rule.Payload)
		if err != nil {
			log.Println("Error processing payload", err)
			continue
		}
		if payloadValErr != nil {
			log.Println("Invalid Payload", payloadValErr)
			continue
		}

		switch rule.EarnBy {
		case constants.AMOUNT_SPENT:
			payload := untypedPayload.(inputs.AmountSpent)
			var earnableValue float64 = 0
			netTotal := order.TotalAfterSurcounts
			for _, surcount := range order.Surcounts {
				if deductibleCategories[surcount.Category] {
					netTotal = netTotal - float32(surcount.Value)
				}
			}
			netTotal = netTotal - float32(order.Tip)

			if payload.IncludeTaxInAmountSpent {
				earnableValue = utils.CentsToDollars(float64(netTotal))
			} else {
				// exclude tax value from total points
				var totalTax float64 = 0
				for _, tax := range order.Taxes {
					totalTax += float64(tax.Value)
				}
				earnableValue = utils.CentsToDollars(float64(netTotal) - totalTax)
			}

			rulePoints += int32(math.Floor((earnableValue / float64(payload.AmountSpent)) * float64(*rule.PointsEarned)))

		case constants.PRODUCT_PURCHASE:
			payload := untypedPayload.(inputs.ApplicableItem)
			productMaps := make(map[string]inputs.EarnableItem)
			for _, product := range payload.ApplicableItems {
				productMaps[product.RefId] = product
			}
			// iterate thru all the item to find matching ones
			for _, item := range order.Items {
				var itemIds []string

				itemIds = append(itemIds, item.PosId)

				for _, includedItem := range item.IncludedItems {
					itemIds = append(itemIds, includedItem.PosId)
				}

				matched, found := utils.FindFirstMatch(itemIds, productMaps)
				if found && matched.Type == constants.PRODUCT {
					var productPoints int32 = 0
					if matched.PointsEarned != nil {
						productPoints = int32(*matched.PointsEarned) * int32(item.Quantity)
					} else {
						productPoints = int32(*rule.PointsEarned) * int32(item.Quantity)
					}
					earningItems = append(earningItems, models.LoyaltyEarningItem{
						Items:  mapEarnableItemToModel(matched),
						Points: productPoints,
					})
					rulePoints += productPoints
				}
				// item does not match with any earnable product
			}
		case constants.CATEGORY_PURCHASE:
			// TODO: handle category purchase
			// payload := untypedPayload.(inputs.ApplicableItem)
		}

		if rulePoints != 0 {
			points += rulePoints
			earningDetail := models.EarningDetail{
				Rule:   &rule,
				Points: rulePoints,
			}
			if len(earningItems) > 0 {
				earningDetail.Items = earningItems
			}
			earningDetails = append(earningDetails, earningDetail)
		}
	}

	return points, earningDetails, nil
}

func ClaimEarnedPointsAndDetails(ctx context.Context, orgId string, order models.Order, memberId string) (int32, []models.EarningDetail, error) {
	cleanOrder, err := ApplyFreeItemQuantityReduction(ctx, orgId, order)
	if err != nil {
		return 0, nil, err
	}

	points, earningDetails, err := CalculateEarningDetailsForOrder(ctx, orgId, cleanOrder)
	if err != nil {
		return 0, nil, err
	}
	memberActivity := models.Activity{
		Action:        string(constants.Action(constants.EARNED_POINTS)),
		BalanceChange: &points,
	}
	err = BatchActivityToCtx(ctx, orgId, memberId, order.PosLocationId, memberActivity)
	if err != nil {
		slog.Error("Error creating activity: ", "error", err.Error())
	}
	return points, earningDetails, nil
}

func ClaimEarnedPoints(ctx context.Context, orgId string, order models.Order, memberId string) (int32, error) {
	cleanOrder, err := ApplyFreeItemQuantityReduction(ctx, orgId, order)
	if err != nil {
		return 0, err
	}

	points, err := CalculatePointsForOrder(ctx, orgId, cleanOrder)
	if err != nil {
		return 0, err
	}
	memberActivity := models.Activity{
		Action:        string(constants.Action(constants.EARNED_POINTS)),
		BalanceChange: &points,
	}
	err = BatchActivityToCtx(ctx, orgId, memberId, order.PosLocationId, memberActivity)
	if err != nil {
		slog.Error("Error creating activity: ", "error", err.Error())
	}
	return points, nil
}

func ApplyFreeItemQuantityReduction(ctx context.Context, orgId string, order models.Order) (models.Order, error) {
	rewardRulesRepo := repositories.GetRewardRuleRepository()
	allRules, err := rewardRulesRepo.GetAllRewardRules(ctx, orgId)
	if err != nil {
		return order, err
	}

	redeemedRewardsMap := make(map[string]models.OrderReward)
	for _, reward := range order.Loyalty.RedeemedRewards {
		redeemedRewardsMap[reward.RewardId] = reward
	}

	for _, rule := range allRules {
		matchedRule, redeemed := redeemedRewardsMap[rule.ID]
		if rule.RewardType == constants.DISCOUNT_FREE_ITEM && redeemed {
			untypedPayload, payloadValErr, err := utils.TransformPayload(rule.RewardType, rule.Payload)
			if err != nil {
				slog.Error(fmt.Sprintf("Error processing payload  %s", err.Error()))
				continue
			}
			if payloadValErr != nil {
				slog.Error(fmt.Sprintf("Invalid Payload  %s", payloadValErr))
				continue
			}
			payload := untypedPayload.(inputs.ApplicableRewardItems)
			productMaps := make(map[string]inputs.RewardItem)
			for _, product := range payload.ApplicableItems {
				productMaps[product.RefId] = product
			}

			var rewardQuantity float64 = float64(matchedRule.Quantity)
			for i, item := range order.Items {
				var itemIds []string

				itemIds = append(itemIds, item.PosId)

				for _, includedItem := range item.IncludedItems {
					itemIds = append(itemIds, includedItem.PosId)
				}

				matched, found := utils.FindFirstMatch(itemIds, productMaps)
				if found && matched.Type == constants.PRODUCT && rewardQuantity > 0 {
					if order.Items[i].Quantity <= rewardQuantity {
						// If item quantity is less than or equal to reward quantity, subtract the entire quantity
						rewardQuantity -= order.Items[i].Quantity
						order.Items[i].Quantity = 0
					} else {
						// If item quantity is greater than reward quantity, just subtract the reward quantity
						order.Items[i].Quantity -= rewardQuantity
						rewardQuantity = 0
						break
					}
				}
			}
		}
	}

	return order, nil
}

func mapEarnableItemToModel(item inputs.EarnableItem) models.EarnableItem {
	return models.EarnableItem{
		RefId:        item.RefId,
		Type:         item.Type,
		PointsEarned: item.PointsEarned,
	}
}
