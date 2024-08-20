package utils

func Map[Input, Output any](array []Input, mapFn func(Input) Output) []Output {
	result := make([]Output, len(array))
	for i := range array {
		result[i] = mapFn(array[i])
	}
	return result
}
