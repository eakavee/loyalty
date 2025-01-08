package inputs

type GenerateOtpInput struct {
	Phone   string `json:"phone" validate:"required" message:"Phone number is required"`
	StoreId string `json:"storeId" validate:"required" message:"Store id is required"`
}

type ValidateOtpInput struct {
	Passcode string `json:"passcode" validate:"required" message:"Invalid OTP"`
	Phone    string `json:"phone" validate:"required" message:"Phone number is required"`
	StoreId  string `json:"storeId" validate:"required" message:"Store id is required"`
}
