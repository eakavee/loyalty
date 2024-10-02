package services

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	assets "oolio/loyalty-management-service/assets/apple-wallet"
	"oolio/loyalty-management-service/core"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/utils"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

var cachedSigingKey *utils.SigningInformation

func CreateSignedAndZippedPassArchive(ctx context.Context, w http.ResponseWriter, r *http.Request, program *models.Program, member *models.Member) ([]byte, error) {
	// Build files for the Pass
	files := make(map[string][]byte)

	// Build pass.json
	memberAppUrl := os.Getenv("LOYALTY_MEMBER_APP_URL")
	rewardUrl := fmt.Sprintf("%s/%s/member/%s", memberAppUrl, *program.PageSlug, member.ID)

	rewardList, err := core.GetAvailableRewards(ctx, program.GetOrgId(), member.ID, "")
	if err != nil {
		return nil, err
	}

	pass := &models.ApplePassFields{
		FormatVersion:      1,
		LogoText:           &program.Name,
		Description:        &program.Name,
		OrganizationName:   program.Name,
		PassTypeIdentifier: os.Getenv("APPLE_PASS_TYPE_ID"),
		SerialNumber:       member.Code,
		TeamIdentifier:     os.Getenv("APPLE_TEAM_ID"),
		Barcode: models.Barcode{
			Format:          "PKBarcodeFormatCode128",
			Message:         member.Code,
			MessageEncoding: "ISO-8859-1",
			AltText:         &member.Code,
		},
		UserInfo: &map[string]string{
			"memberName":     fmt.Sprintf("%s %s", member.FirstName, member.LastName),
			"loyaltyNumber":  member.Code,
			"loyaltyPoints":  fmt.Sprintf("%d", rewardList.AvailableBalance),
			"loyaltyRewards": fmt.Sprintf("%d", len(rewardList.AvailableRewards)),
		},
		Generic: models.Generic{
			HeaderFields: &[]models.Field{
				{Key: "points", Label: program.PluralTerm, Value: fmt.Sprintf("%d", rewardList.AvailableBalance)},
			},
			SecondaryFields: []models.Field{
				{Key: "name", Label: "Name", Value: member.FirstName + " " + member.LastName},
				{Key: "rewards", Label: "Rewards", Value: fmt.Sprintf("%d", len(rewardList.AvailableRewards)), ChangeMessage: "You now have a total of %@ rewards!"},
			},
			AuxiliaryFields: []models.Field{
				{Key: "member_since", Label: "Member Since", Value: utils.FormatUnixTimestamp(int64(member.CreatedAt))},
			},
			BackFields: []models.Field{
				{Key: "member_code", Label: "Membership number", Value: member.Code},
				{Key: "points_back", Label: program.PluralTerm, Value: fmt.Sprintf("%d", rewardList.AvailableBalance), ChangeMessage: fmt.Sprintf("Your new %s balance is %%@", program.PluralTerm)},
				{Key: "rewards_url", Label: "Your rewards", Value: rewardUrl, AttributedValue: fmt.Sprintf("<a href='%s'>See more</a>", rewardUrl)},
				{Key: "member_since_back", Label: "Member Since", Value: utils.FormatUnixTimestamp(int64(member.CreatedAt))},
			},
		},
		WebServiceURL:       fmt.Sprintf("%s/apple-wallet/organization/%s/members/%s", os.Getenv("LOYALTY_SERVICE_API_URL"), program.GetOrgId(), member.ID),
		AuthenticationToken: os.Getenv("APPLE_AUTH_TOKEN"),
	}

	if program.BrandColor != nil {
		pass.BackgroundColor = program.BrandColor

		labelColor := utils.GetContrastYiq(*program.BrandColor)
		pass.LabelColor = &labelColor
		pass.ForegroundColor = &labelColor
	} else {
		defaultBrandColor := "#000000"
		pass.BackgroundColor = &defaultBrandColor

		labelColor := utils.GetContrastYiq(defaultBrandColor)
		pass.LabelColor = &labelColor
		pass.ForegroundColor = &labelColor
	}

	passBytes, err := json.Marshal(pass)
	if err != nil {
		return nil, err
	}
	files["pass.json"] = passBytes

	if program.Logo != nil {
		// Download the image from the S3 URL
		logo, err := http.Get(*program.Logo)
		if err != nil {
			return nil, err
		}
		defer logo.Body.Close()

		// Read the image data into a byte slice
		logoBytes, err := io.ReadAll(logo.Body)
		if err != nil {
			return nil, err
		}

		files["icon.png"] = logoBytes
		files["logo.png"] = logoBytes
	} else {
		logoBytes := assets.OolioLogo

		files["icon.png"] = logoBytes
		files["logo.png"] = logoBytes
	}

	// Create a map to store the file names and their corresponding SHA-1 hashes
	manifest := make(map[string]string)
	for name, data := range files {
		hash := sha1.New()
		hash.Write(data)
		manifest[name] = fmt.Sprintf("%x", hash.Sum(nil))
	}

	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		return nil, err
	}
	files["manifest.json"] = manifestBytes

	// Generate signature
	signer, err := getSigningKey()
	if err != nil {
		return nil, err
	}

	// Create a PKCS7 signed message
	signature, err := utils.SignManifestFile(manifestBytes, signer)

	if err != nil {
		return nil, err
	}
	files["signature"] = signature

	// Compress files into .pkpass file
	passZip, err := utils.ZipFiles(files)
	if err != nil {
		return nil, err
	}

	return passZip, nil
}

func getSigningKey() (*utils.SigningInformation, error) {
	if cachedSigingKey != nil {
		return cachedSigingKey, nil
	}

	appleWWDRCAFile := assets.AppleWWDRCAFile

	privateKeyFile, err := os.ReadFile("assets/apple-wallet/PrivateKey.pem")
	if err != nil {
		return nil, err
	}

	publicKeyFile, err := os.ReadFile("assets/apple-wallet/Certificate.pem")
	if err != nil {
		return nil, err
	}

	privateKey, _ := pem.Decode(privateKeyFile)
	pk, err := x509.ParsePKCS8PrivateKey(privateKey.Bytes)
	if err != nil {
		return nil, err
	}

	publicKey, _ := pem.Decode(publicKeyFile)
	cer, err := x509.ParseCertificate(publicKey.Bytes)
	if err != nil {
		return nil, err
	}
	if err := utils.VerifyCertificate(cer); err != nil {
		return nil, fmt.Errorf("error verifying Signing Certificate: %w", err)
	}

	wwdrca, err := x509.ParseCertificate(appleWWDRCAFile)
	if err != nil {
		return nil, err
	}
	if err := utils.VerifyCertificate(wwdrca); err != nil {
		return nil, fmt.Errorf("error verifying Apple WWDRCAFile: %w", err)
	}

	cachedSigingKey = &utils.SigningInformation{
		AppleWWDRCACert: wwdrca,
		PrivateKey:      pk.(*rsa.PrivateKey),
		SigningCert:     cer,
	}

	return cachedSigingKey, nil
}

// Load private key from .p8 file
func loadPrivateKey() (*ecdsa.PrivateKey, error) {
	keyData, err := os.ReadFile("assets/apple-wallet/AuthKey.p8")
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(keyData)
	if block == nil {
		return nil, errors.New("failed to decode PEM block containing key")
	}

	// Parse the PKCS8 private key
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse PKCS8 private key: %w", err)
	}

	// Type assert to *ecdsa.PrivateKey, as this is what APNs requires
	ecdsaKey, ok := key.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("not an ECDSA private key")
	}

	return ecdsaKey, nil
}

// Generate JWT token
func generateJWTToken(keyID string, teamID string) (string, error) {
	privateKey, err := loadPrivateKey()
	if err != nil {
		return "", err
	}

	// Create the JWT claims, which includes the token expiry time
	claims := jwt.MapClaims{
		"iss": teamID,
		"iat": time.Now().Unix(),
	}

	// Create a new token
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)

	// Add the key ID header
	token.Header["kid"] = keyID

	// Sign the token with the private key
	return token.SignedString(privateKey)
}

// AlertPayload defines the structure of the notification payload
type AlertPayload struct {
	Aps ApsPayload `json:"aps"`
}

// ApsPayload defines the aps structure for an alert notification
type ApsPayload struct {
	Alert AlertBody `json:"alert"`
	Sound string    `json:"sound,omitempty"`
	Badge int       `json:"badge,omitempty"`
}

// AlertBody defines the structure of the alert body
type AlertBody struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func PushNotifications(ctx context.Context, member models.Member, title string, body string) {
	orgId := member.GetOrgId()
	memberId := member.ID
	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		slog.Error("Error getting program", "error", err)
		return
	}

	if program == nil || !program.Enabled || program.PageSlug == nil || *program.PageSlug == "" {
		return
	}

	// Generate JWT Token
	jwtToken, err := generateJWTToken(os.Getenv("APPLE_KEY_ID"), os.Getenv("APPLE_TEAM_ID"))
	if err != nil {
		slog.Error("Error generating JWT token", "error", err)
		return
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Create the alert payload
	payload := AlertPayload{
		Aps: ApsPayload{
			Alert: AlertBody{
				Title: title,
				Body:  body,
			},
			// Sound: "default",
			Badge: 1,
		},
	}

	// Marshal the payload into JSON
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		slog.Error("Error during post request to Apple", "error", err)
		return
	}

	// Get Device IDs for this member
	applePassRepo := repositories.GetApplePassRepository()
	devices, err := applePassRepo.GetDevicesByMemberId(ctx, orgId, memberId)
	if err != nil {
		slog.Error("Error during get devices by member id", "error", err)
		return
	}

	// Get pass by serial/code
	pass, err := applePassRepo.GetPassByMemberIdAndSerial(ctx, orgId, memberId, member.Code)
	if err != nil || pass == nil {
		slog.Error("Error during get Pass to Update LastUpdate", "error", err)
		return
	}

	// Flag to check pushed notification successfully
	isPushed := false
	// Loop and send the push notification to all devices
	for _, device := range devices {
		url := "https://api.push.apple.com/3/device/" + device.PushToken

		// Create the HTTP request
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(payloadBytes))
		if err != nil {
			slog.Error("Error during post request to Apple", "error", err)
			return
		}

		// Set headers
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", jwtToken))
		req.Header.Set("apns-topic", pass.PassTypeIdentifier)
		req.Header.Set("apns-push-type", "alert")
		req.Header.Set("Content-Type", "application/json")

		// Send the request
		resp, err := client.Do(req)
		if err != nil {
			slog.Error("Error during post request to Apple", "error", err)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusGone {
			// Member is un-registered, delete from DB
			applePassRepo.RemoveDevice(ctx, orgId, memberId, device.DeviceLibraryIdentifier)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			slog.Error("Error during post request to Apple", "error", err)
			continue
		}

		isPushed = true
	}

	if isPushed {
		// Set ApplePass.UpdatedAt
		applePassRepo.UpdateLastUpdatePass(ctx, orgId, memberId, *pass, time.Now().UnixMilli())
	}

}
