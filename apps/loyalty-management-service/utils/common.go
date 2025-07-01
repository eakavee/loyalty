package utils

import (
	"math"
)

func Map[Input, Output any](array []Input, mapFn func(Input) Output) []Output {
	result := make([]Output, len(array))
	for i := range array {
		result[i] = mapFn(array[i])
	}
	return result
}

func MaxBy[Element any](arr []Element, byFn func(element Element) float64) *float64 {
	if len(arr) == 0 {
		return nil
	}
	max := byFn(arr[0])
	for i := 1; i < len(arr); i++ {
		element := arr[i]
		max = math.Max(max, byFn(element))
	}
	return &max
}

func MapBy[Element any](arr []Element, byFn func(element Element) string) map[string]Element {
	if len(arr) == 0 {
		return nil
	}
	result := make(map[string]Element)
	for _, el := range arr {
		key := byFn(el)
		result[key] = el
	}
	return result
}

func FindFirstMatch[T any](posIds []string, productMaps map[string]T) (T, bool) {
	for _, posId := range posIds {
		if val, exists := productMaps[posId]; exists {
			return val, true
		}
	}
	var zero T
	return zero, false
}
