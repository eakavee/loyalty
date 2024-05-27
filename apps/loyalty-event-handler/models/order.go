package models

type Order struct {
	Id               string `json:"id"`
	ExternalOrderRef string `json:"externalOrderRef"`
	PosLocationId    string `json:"posLocationId"`
	Status           string `json:"status"`

	Loyalty *OrderLoyalty `json:"loyalty"`
}

type OrderLoyalty struct {
	MemberId string `json:"memberId"`
}
