package utils

import (
	"oolio/loyalty-management-service/models"
)

func FlattenOrderSurcounts(order models.Order) []models.Surcounts {
	return append(
		flatMap(order.Items, func(item models.OrderItem) []models.Surcounts {
			return item.Surcounts
		}),
		order.Surcounts...,
	)
}

func FindSurcountById(surcounts []models.Surcounts, targetId string) (models.Surcounts, bool) {
	for _, surcount := range surcounts {
		if surcount.PosId == targetId {
			return surcount, true
		}
	}
	return models.Surcounts{}, false // Return zero value and false if not found
}

// Helper function to flatten and map slice
func flatMap[T, U any](items []T, f func(T) []U) []U {
	var result []U
	for _, item := range items {
		result = append(result, f(item)...)
	}
	return result
}
