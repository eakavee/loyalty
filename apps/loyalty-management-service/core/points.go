package core

import (
	"context"
	"log"
	"math"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/utils"
	"slices"
)

func CalculatePointsForOrder(ctx context.Context, orgId string, order models.Order) (int32, error) {
	earningRulesRepo := repositories.GetEarningRuleRepository()
	allRules, err := earningRulesRepo.GetAllEarningRules(ctx, orgId)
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
			if payload.IncludeTaxInAmountSpent {
				earnableValue = utils.CentsToDollars(float64(order.TotalAfterSurcounts))
			} else {
				// exclude tax value from total points
				var totalTax float64 = 0
				for _, tax := range order.Taxes {
					totalTax += float64(tax.Value)
				}
				earnableValue = utils.CentsToDollars(float64(order.TotalAfterSurcounts) - totalTax)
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
				matched, found := productMaps[item.PosId]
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

func ClaimEarnedPoints(ctx context.Context, orgId string, order models.Order, memberId string) (int32, error) {
	points, err := CalculatePointsForOrder(ctx, orgId, order)
	if err != nil {
		return 0, err
	}
	memberActivity := models.Activity{
		Action:        string(constants.Action(constants.EARNED_POINTS)),
		BalanceChange: &points,
	}
	err = MemberActivities(ctx, orgId, memberId, order.PosLocationId, memberActivity)
	if err != nil {
		log.Printf("Error creating activity: %s", err.Error())
	}
	return points, nil
}
