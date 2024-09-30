package services

import (
	"context"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"oolio/loyalty-management-service/core"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/utils"
	"os"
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
		Generic: models.Generic{
			HeaderFields: &[]models.Field{
				{Key: "points", Label: "Points", Value: fmt.Sprintf("%d", rewardList.AvailableBalance)},
			},
			SecondaryFields: []models.Field{
				{Key: "name", Label: "Name", Value: member.FirstName + " " + member.LastName},
				{Key: "rewards", Label: "Rewards", Value: fmt.Sprintf("%d", len(rewardList.AvailableRewards))},
			},
			AuxiliaryFields: []models.Field{
				{Key: "member_since", Label: "Member Since", Value: utils.FormatUnixTimestamp(int64(member.CreatedAt))},
			},
			BackFields: []models.Field{
				{Key: "member_code", Label: "Membership number", Value: member.Code},
				{Key: "points", Label: "Points", Value: fmt.Sprintf("%d", rewardList.AvailableBalance)},
				{Key: "rewards_url", Label: "Your rewards", Value: rewardUrl},
				{Key: "member_since", Label: "Member Since", Value: utils.FormatUnixTimestamp(int64(member.CreatedAt))},
			},
		},
		WebServiceURL:       fmt.Sprintf("https://%s/api/v0/apple-wallet/organization/%s/members/%s/", r.Host, program.GetOrgId(), member.ID),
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
		defaultLogo := "assets/logo/oolio-brandmark-primary.png"
		logo, err := os.Open(defaultLogo)
		if err != nil {
			return nil, err
		}
		defer logo.Close()

		logoBytes, err := io.ReadAll(logo)
		if err != nil {
			return nil, err
		}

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

	appleWWDRCAFile, err := os.ReadFile("assets/apple-wallet/AppleWWDRMPCA1G1.cer")
	if err != nil {
		return nil, err
	}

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
