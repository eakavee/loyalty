package oomResponse

type Source string
type PosBrand string

const (
	SOURCE_POS      Source = "pos"
	SOURCE_PARTNERS Source = "partners"
	SOURCE_ALL      Source = "all"
)

const (
	OOLIO_POS     PosBrand = "oolio"
	BEPOZ_POS     PosBrand = "bepoz"
	DELIVERIT_POS PosBrand = "deliverit"
)

type Response struct {
	Success bool   `json:"success"`
	Data    []Data `json:"data"`
}

type Data struct {
	ID                    string                 `json:"id"`
	PosLocationId         string                 `json:"posLocationId"`
	Name                  string                 `json:"name"`
	WebhookUrl            string                 `json:"webhookUrl"`
	CreatedAt             string                 `json:"createdAt"`
	POSBrand              PosBrand               `json:"posBrand"`
	Organization          string                 `json:"organization"`
	MerchantCode          string                 `json:"merchantCode"`
	EndpointId            string                 `json:"endpointId"`
	PosConnectionSettings *PosConnectionSettings `json:"posConnectionSettings"`
}

type PosConnectionSettings struct {
	ApiUrl                string `json:"apiUrl"`
	MacKey                string `json:"macKey"`
	TillId                string `json:"tillId"`
	OperatorId            string `json:"operatorId"`
	MemberAccountGroupId  string `json:"memberAccountGroupId"`
	MemberAccountTemplate string `json:"memberAccountTemplate"`
	MemberAccountPrefix   string `json:"memberAccountPrefix"`
	GuestAccountGroupId   string `json:"guestAccountGroupId"`
	GuestAccountTemplate  string `json:"guestAccountTemplate"`
	GuestAccountPrefix    string `json:"guestAccountPrefix"`
	FallbackAccountId     string `json:"fallbackAccountId"`
}
