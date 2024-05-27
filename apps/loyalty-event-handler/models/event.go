package models

type Event[D any] struct {
	Data D      `json:"data"`
	Type string `json:"type"`
}
