package models

type CursorPage[T any] struct {
	NextCursor string `json:"nextCursor"`
	Limit      int32  `json:"limit"`
	Items      []T    `json:"items"`
}
