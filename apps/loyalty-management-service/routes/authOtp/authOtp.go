package authotp

import (
	"encoding/base32"
	"log/slog"
	"net/http"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/notifications"
	"oolio/loyalty-management-service/utils"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

func Routes(router chi.Router) {
	router.Group(func(r chi.Router) {
		r.Post("/generate", GenerateOtp)
		r.Post("/validate", ValidateOtp)
	})
}

const (
	OTPPeriod     = 120
	OTPDigits     = 4
	OTPSkew       = 1
	SMSSourceName = "Oolio"
	SMSFormat     = "SMS"
)

func GenerateOtp(w http.ResponseWriter, req *http.Request) {
	var input inputs.GenerateOtpInput

	if validationError := utils.ValidateRequestBody(req, &input); validationError != nil {
		render.JSON(w, req, validationError)
		return
	}

	slog.Info("Generating OTP:", "Phone", input.Phone)

	secret := os.Getenv("TOTP_SECRET")
	utf8string := secret + input.StoreId + input.Phone
	timeNow := time.Now()
	secretKey := base32.StdEncoding.EncodeToString([]byte(utf8string))

	passcode, err := totp.GenerateCodeCustom(secretKey, timeNow, totp.ValidateOpts{
		Period:    OTPPeriod,
		Skew:      OTPSkew,
		Digits:    otp.Digits(otp.Digits.Length(OTPDigits)),
		Algorithm: otp.AlgorithmSHA256,
	})

	if err != nil {
		slog.Error("Error generating passcode: ", slog.Any("error", err))
		render.Render(w, req, models.ErrorMessageResponse{
			StatusCode: 500,
			Status:     http.StatusText(http.StatusInternalServerError),
			Message:    "Error generating verification code",
		})
		return
	}

	// Send passcode through sms
	var smsBody = notifications.SmsBody{
		Messages: []notifications.MessageData{
			{
				SourceNumber:      SMSSourceName,
				DestinationNumber: input.Phone,
				Content:           "Your verification code is " + passcode,
				Format:            SMSFormat,
			},
		},
	}

	res, err := notifications.SendSMS(smsBody)

	if err != nil {
		slog.Error("Error sending sms: ", slog.Any("error", err))
		render.Render(w, req, models.ErrorMessageResponse{
			StatusCode: 500,
			Status:     http.StatusText(http.StatusInternalServerError),
			Message:    "Error sending verification code",
		})
		return
	}

	slog.Info("Passcode successfully sent", "response", string(res))
	render.JSON(w, req, map[string]interface{}{
		"status":  http.StatusText(http.StatusOK),
		"message": "OTP successfully sent",
	})
}

func ValidateOtp(w http.ResponseWriter, req *http.Request) {
	var input inputs.ValidateOtpInput

	if validationError := utils.ValidateRequestBody(req, &input); validationError != nil {
		render.JSON(w, req, validationError)
		return
	}

	slog.Info("Validating passcode", "Phone", input.Phone, "Passcode", input.Passcode)

	secret := os.Getenv("TOTP_SECRET")
	utf8string := secret + input.StoreId + input.Phone
	secretKey := base32.StdEncoding.EncodeToString([]byte(utf8string))

	isValid, err := totp.ValidateCustom(input.Passcode, secretKey, time.Now(), totp.ValidateOpts{
		Period:    OTPPeriod,
		Skew:      OTPSkew,
		Digits:    otp.Digits(otp.Digits.Length(OTPDigits)),
		Algorithm: otp.AlgorithmSHA256,
	})
	slog.Info("Passcode Validation", "Phone", input.Phone, "result", strconv.FormatBool(isValid))

	if err != nil {
		slog.Error("Error validating verification code:", slog.Any("error", err))
		render.Render(w, req, models.ErrorMessageResponse{
			StatusCode: 500,
			Status:     http.StatusText(http.StatusInternalServerError),
			Message:    "Error validating verification code",
		})
		return
	}
	if !isValid {
		render.Render(w, req, models.ErrorMessageResponse{
			StatusCode: 400,
			Status:     http.StatusText(http.StatusBadRequest),
			Message:    "Invalid verification code",
		})
		return
	}
	data := map[string]interface{}{
		"status":  http.StatusText(http.StatusOK),
		"message": "Verification successful",
	}

	render.JSON(w, req, data)
}
