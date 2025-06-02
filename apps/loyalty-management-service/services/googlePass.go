package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"oolio/loyalty-management-service/core"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/utils"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt"
	"golang.org/x/oauth2/google"
	oauthJwt "golang.org/x/oauth2/jwt"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
	"google.golang.org/api/walletobjects/v1"
)

// [END imports]
// [END setup]

type googleGenericPass struct {
	credentials *oauthJwt.Config
	service     *walletobjects.Service
}

// [START auth]
// Create authenticated HTTP client using a service account file.
func (pass *googleGenericPass) auth() (*googleGenericPass, error) {
	googleCredentials, err := os.ReadFile("assets/google-wallet/credentials.json")
	if err != nil {
		return nil, err
	}
	credentials, err := google.JWTConfigFromJSON(googleCredentials, walletobjects.WalletObjectIssuerScope)
	if err != nil {
		slog.Error("Unable to load credentials:", "error", err)
		return nil, err
	}
	pass.credentials = credentials
	if pass.credentials == nil {
		slog.Error("Credential is nil:", "error", err)
		return nil, err
	}
	pass.service, err = walletobjects.NewService(context.Background(), option.WithCredentialsJSON(googleCredentials))
	if err != nil || pass.service == nil {
		slog.Error("Unable to create service:", "error", err)
		return nil, err
	}
	return pass, nil
}

// [END auth]

// [START createClass]
// Create a class.
func (pass *googleGenericPass) createOrUpdateClass(issuerId, classSuffix string, program *models.Program) (*walletobjects.GenericClass, error) {
	classId := fmt.Sprintf("%s.%s", issuerId, classSuffix)
	existClass, err := pass.service.Genericclass.Get(classId).Do()
	if err != nil {
		// Pass is not found (not exist)
		if gErr, ok := err.(*googleapi.Error); ok && gErr.Code == http.StatusNotFound {
			// Do nothing
		} else {
			return nil, err
		}
	}

	var genericClass *walletobjects.GenericClass
	if existClass != nil {
		genericClass = existClass
	} else {
		genericClass = new(walletobjects.GenericClass)
		genericClass.Id = classId
	}

	genericClass.CallbackOptions = &walletobjects.CallbackOptions{
		Url: fmt.Sprintf("%s/google-wallet/organization/%s/callback", os.Getenv("LOYALTY_SERVICE_API_URL"), program.GetOrgId()),
	}
	genericClass.ClassTemplateInfo = &walletobjects.ClassTemplateInfo{
		CardTemplateOverride: &walletobjects.CardTemplateOverride{
			CardRowTemplateInfos: []*walletobjects.CardRowTemplateInfo{
				{
					TwoItems: &walletobjects.CardRowTwoItems{
						StartItem: &walletobjects.TemplateItem{
							FirstValue: &walletobjects.FieldSelector{
								Fields: []*walletobjects.FieldReference{
									{
										FieldPath: "object.textModulesData['points']",
									},
								},
							},
						},
						EndItem: &walletobjects.TemplateItem{
							FirstValue: &walletobjects.FieldSelector{
								Fields: []*walletobjects.FieldReference{
									{
										FieldPath: "object.textModulesData['rewards']",
									},
								},
							},
						},
					},
				},
				{
					OneItem: &walletobjects.CardRowOneItem{
						Item: &walletobjects.TemplateItem{
							FirstValue: &walletobjects.FieldSelector{
								Fields: []*walletobjects.FieldReference{
									{
										FieldPath: "object.textModulesData['member_since']",
									},
								},
							},
						},
					},
				},
			},
		},
	}

	if existClass != nil {
		updatedPass, err := pass.service.Genericclass.Update(genericClass.Id, genericClass).Do()
		if err != nil {
			return nil, err
		}
		return updatedPass, nil
	} else {
		newPass, err := pass.service.Genericclass.Insert(genericClass).Do()
		if err != nil {
			return nil, err
		}
		return newPass, nil
	}
}

// [END createClass]

// [START createObject]
// Create an object.
func (pass *googleGenericPass) createOrUpdateObject(ctx context.Context, issuerId, classSuffix, objectSuffix string, program *models.Program, member *models.Member, sendMessage bool) (*walletobjects.GenericObject, error) {
	objectId := fmt.Sprintf("%s.%s", issuerId, objectSuffix)
	existObject, err := pass.service.Genericobject.Get(objectId).Do()
	if err != nil {
		if gErr, ok := err.(*googleapi.Error); ok && gErr.Code == http.StatusNotFound {
			//
		} else {
			slog.Error("Error during get Pass Object", "error", err)
			return nil, err
		}
	}

	var genericObject *walletobjects.GenericObject

	if existObject != nil {
		genericObject = existObject
	} else {
		genericObject = new(walletobjects.GenericObject)
		genericObject.Id = objectId
		genericObject.ClassId = fmt.Sprintf("%s.%s", issuerId, classSuffix)
	}

	genericObject.State = "ACTIVE"
	genericObject.Barcode = &walletobjects.Barcode{
		Type:          "CODE_128",
		Value:         member.Code,
		AlternateText: member.Code,
	}
	genericObject.CardTitle = &walletobjects.LocalizedString{
		DefaultValue: &walletobjects.TranslatedString{
			Language: "en-us",
			Value:    program.Name,
		},
	}
	genericObject.Subheader = &walletobjects.LocalizedString{
		DefaultValue: &walletobjects.TranslatedString{
			Language: "en-us",
			Value:    "Name",
		},
	}
	genericObject.Header = &walletobjects.LocalizedString{
		DefaultValue: &walletobjects.TranslatedString{
			Language: "en-us",
			Value:    member.GetFullName(),
		},
	}

	if program.BrandColor != nil {
		genericObject.HexBackgroundColor = *program.BrandColor
	} else {
		genericObject.HexBackgroundColor = "#000000"
	}

	if program.Logo != nil {
		genericObject.Logo = &walletobjects.Image{
			SourceUri: &walletobjects.ImageUri{
				Uri: *program.Logo,
			},
		}
	}

	memberAppUrl := os.Getenv("LOYALTY_MEMBER_APP_URL")
	rewardUrl := fmt.Sprintf("%s/%s/member/%s", memberAppUrl, *program.PageSlug, member.ID)
	genericObject.LinksModuleData = &walletobjects.LinksModuleData{
		Uris: []*walletobjects.Uri{
			{
				Id:          "VIEW_REWARDS",
				Uri:         rewardUrl,
				Description: "View Rewards",
			},
		},
	}
	rewardList, err := core.GetAvailableRewards(ctx, program.GetOrgId(), member.ID, "")
	if err != nil {
		slog.Error("Error during get available reward", "error", err)
		return nil, err
	}

	genericObject.TextModulesData = []*walletobjects.TextModuleData{
		{
			Id:     "membership_number",
			Header: "Membership Number",
			Body:   member.Code,
		},
		{
			Id:     "points",
			Header: program.PluralTerm,
			Body:   fmt.Sprintf("%d", rewardList.AvailableBalance),
		},
		{
			Id:     "rewards",
			Header: "Rewards",
			Body:   fmt.Sprintf("%d", len(rewardList.AvailableRewards)),
		},
		{
			Id:     "member_since",
			Header: "Member Since",
			Body:   utils.FormatUnixTimestamp(int64(member.CreatedAt)),
		},
	}

	if existObject == nil {
		if program.Description != nil && *program.Description != "" {
			// Very first message with program description
			genericObject.Messages = []*walletobjects.Message{
				{
					Header:      program.Name,
					Body:        *program.Description,
					MessageType: "TEXT_AND_NOTIFY",
				},
			}
		}
		object, err := pass.service.Genericobject.Insert(genericObject).Do()
		if err != nil {
			slog.Error("Insert Generic object failed", "error", err)
			return nil, err
		} else {
			return object, nil
		}
	} else {
		if sendMessage {
			if len(existObject.Messages) > 0 {
				// Reset existing messages
				existObject.Messages = []*walletobjects.Message{}
				_, err2 := pass.service.Genericobject.Update(existObject.Id, existObject).Do()
				if err2 != nil {
					slog.Error("Update Generic object failed", "error", err2)
					return nil, err
				}
			}

			genericObject.Messages = []*walletobjects.Message{
				{
					Id:          fmt.Sprintf("message_id_%d", time.Now().UnixMilli()),
					Header:      program.Name,
					Body:        fmt.Sprintf("Hi %s, Your %s are now at %d. Check your Google Wallet to view your balance and see if you've unlocked any rewards!", member.GetName(), strings.ToLower(program.PluralTerm), rewardList.AvailableBalance),
					MessageType: "TEXT_AND_NOTIFY",
				},
			}
		}

		object, err := pass.service.Genericobject.Update(genericObject.Id, genericObject).Do()
		if err != nil {
			slog.Error("Update Generic object failed", "error", err)
			return nil, err
		} else {
			return object, nil
		}
	}

}

// [END createObject]

// [START jwtNew]
// Generate a signed JWT that creates a new pass class and object.
//
// When the user opens the "Add to Google Wallet" URL and saves the pass to
// their wallet, the pass class and object defined in the JWT are
// created. This allows you to create multiple pass classes and objects in
// one API call when the user saves the pass to their wallet.
func (pass googleGenericPass) createJwtNewObjects(issuerId, classSuffix, objectSuffix string, program *models.Program, member *models.Member) (*string, error) {
	genericObject := new(walletobjects.GenericObject)
	genericObject.Id = fmt.Sprintf("%s.%s", issuerId, objectSuffix)
	genericObject.ClassId = fmt.Sprintf("%s.%s", issuerId, classSuffix)
	genericObject.State = "ACTIVE"
	genericObject.Barcode = &walletobjects.Barcode{
		Type:          "CODE_128",
		Value:         member.Code,
		AlternateText: member.Code,
	}
	genericObject.CardTitle = &walletobjects.LocalizedString{
		DefaultValue: &walletobjects.TranslatedString{
			Language: "en-us",
			Value:    program.Name,
		},
	}
	genericObject.Header = &walletobjects.LocalizedString{
		DefaultValue: &walletobjects.TranslatedString{
			Language: "en-us",
			Value:    member.GetFullName(),
		},
	}

	genericJson, _ := json.Marshal(genericObject)
	var payload map[string]any
	json.Unmarshal([]byte(fmt.Sprintf(`
	{
		"genericObjects": [%s]
	}
	`, genericJson)), &payload)
	memberAppUrl := os.Getenv("LOYALTY_MEMBER_APP_URL")
	rewardUrl := fmt.Sprintf("%s/%s/member/%s", memberAppUrl, *program.PageSlug, member.ID)

	claims := jwt.MapClaims{
		"iss":     pass.credentials.Email,
		"aud":     "google",
		"origins": []string{rewardUrl},
		"typ":     "savetowallet",
		"payload": payload,
	}

	// The service account credentials are used to sign the JWT
	key, error := jwt.ParseRSAPrivateKeyFromPEM(pass.credentials.PrivateKey)
	if error != nil {
		return nil, error
	}
	token, error := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
	if error != nil {
		return nil, error
	}

	return &token, nil
}

// [END jwtNew]

func UpdateExistingGooglePass(ctx context.Context, program models.Program, member models.Member) error {
	gPassRepo := repositories.GetGooglePassRepository()
	memberPass, err := gPassRepo.GetPassByMemberId(ctx, program.GetOrgId(), member.ID)
	if err != nil {
		slog.Error("Error during get Google pass by member Id", "error", err)
		return err
	}

	if memberPass == nil {
		slog.Info("Attempting to update a non-existent pass, skipping", "memberId", member.ID)
		return nil
	}

	issuerId := os.Getenv("GOOGLE_ISSUER_ID")
	classSuffix := fmt.Sprintf("org_%s_membercard", program.GetOrgId())
	objectSuffix := fmt.Sprintf("org_%s_membercard_%s", program.GetOrgId(), member.ID)

	pass := googleGenericPass{}
	_, authError := pass.auth()
	if authError != nil {
		return authError
	}

	_, err = pass.createOrUpdateClass(issuerId, classSuffix, &program)
	if err != nil {
		return err
	}

	_, error := pass.createOrUpdateObject(ctx, issuerId, classSuffix, objectSuffix, &program, &member, true)
	if error != nil {
		return err
	}
	// Update Last Time update pass
	gPassRepo.UpdateLastUpdatePass(ctx, program.GetOrgId(), member.ID, *memberPass, time.Now().UnixMilli())

	return nil
}

func GenerateGooglePass(ctx context.Context, program *models.Program, member *models.Member) (*string, error) {
	issuerId := os.Getenv("GOOGLE_ISSUER_ID")
	classSuffix := fmt.Sprintf("org_%s_membercard", program.GetOrgId())
	objectSuffix := fmt.Sprintf("org_%s_membercard_%s", program.GetOrgId(), member.ID)

	pass := &googleGenericPass{}
	_, authError := pass.auth()
	if authError != nil {
		return nil, authError
	}

	_, err := pass.createOrUpdateClass(issuerId, classSuffix, program)
	if err != nil {
		return nil, err
	}

	_, error := pass.createOrUpdateObject(ctx, issuerId, classSuffix, objectSuffix, program, member, false)
	if error != nil {
		return nil, err
	}

	token, error := pass.createJwtNewObjects(issuerId, classSuffix, objectSuffix, program, member)
	if error != nil {
		return nil, error
	}

	return token, nil
}
