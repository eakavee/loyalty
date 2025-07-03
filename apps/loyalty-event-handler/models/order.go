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

type Transaction struct {
	Amount    int32  `json:"amount"`
	CreatedAt string `json:"createdAt"`
	ID        string `json:"id"`
	Method    string `json:"method"`
	Status    string `json:"status"`
	Trn       string `json:"trn"`
}

type OrderWithTransaction struct {
	Id               string `json:"id"`
	ExternalOrderRef string `json:"externalOrderRef"`
	PosLocationId    string `json:"posLocationId"`
	Status           string `json:"status"`

	Loyalty      *OrderLoyalty `json:"loyalty"`
	Transactions []Transaction `json:"transactions,omitempty"`
}
