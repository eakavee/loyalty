package oomResponse

type Response struct {
	Success bool   `json:"success"`
	Data    []Data `json:"data"`
}

type Data struct {
	ID            string   `json:"id"`
	PosLocationId string   `json:"posLocationId"`
	Name          string   `json:"name"`
	WebhookUrl    string   `json:"webhookUrl"`
	CreatedAt     string   `json:"createdAt"`
	PartnerLinks  []string `json:"partnerLinks"`
	PosBrand      string   `json:"posBrand"`
	Organization  string   `json:"organization"`
	MerchantCode  string   `json:"merchantCode"`
	EndpointId    string   `json:"endpointId"`
}
