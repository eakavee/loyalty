package oomResponse

type Response struct {
	Success bool   `json:"success"`
	Data    []Data `json:"data"`
}

type Data struct {
	PosLocationId string `json:"posLocationId"`
	Name          string `json:"name"`
}
