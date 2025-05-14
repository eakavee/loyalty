package accounts

import (
	"oolio/loyalty-management-service/models"
	"strconv"
)

// Map prices from Bepoz to Loyalty format
func (accountFull *AccountFull) MapAccountProfile() map[string]interface{} {
	return map[string]interface{}{
		"id":        "", // should be loyalty ID
		"firstName": accountFull.FirstName,
		"lastName":  accountFull.LastName,
		"phone":     accountFull.Mobile,
		"email":     accountFull.Email1st,
		"dob":       accountFull.DateBirth,
		"code":      "",
		"balance": map[string]interface{}{
			"availableBalance": ConvertCentsToDollarPoints((*accountFull.PointsEarned - *accountFull.PointsRedeemed) - *accountFull.PointsExpired),
			"lifetimeBalance":  ConvertCentsToDollarPoints((*accountFull.PointsEarned - *accountFull.PointsRedeemed) - *accountFull.PointsExpired),
		},
		"metadata": map[string]interface{}{
			"groupID":       accountFull.GroupID,
			"accountNumber": accountFull.AccNumber,
			"cardNumber":    *accountFull.CardNumber,
		},
		"externalId":      accountFull.AccountID,
		"status":          accountFull.Status,
		"enrolledThrough": "Online Store",
		"enrolledAt":      accountFull.DateTimeJoined,
		"createdAt":       accountFull.DateTimeCreated,
		"updatedAt":       accountFull.DateUpdated,
		"enrolled":        true,
		"preferences": map[string]interface{}{
			"marketingEmails": !accountFull.DoNotEmail,
		},
	}
}

// Map prices from Bepoz to Loyalty format
func (accBalance *AccBalance) MapAccountBalance() models.Balance {
	return models.Balance{
		AvailableBalance: ConvertCentsToDollarPoints(*accBalance.PointBalance),
		LifeTimeBalance:  ConvertCentsToDollarPoints(*accBalance.PointBalance),
	}
}

// Map account from Bepoz to Loyalty format
func (accountFull *AccountFull) MapMember() models.Member {
	return models.Member{
		ID:              strconv.Itoa(accountFull.AccountID),
		ExternalId:      strconv.Itoa(accountFull.AccountID),
		FirstName:       *accountFull.FirstName,
		LastName:        *accountFull.LastName,
		Email:           *accountFull.Email1st,
		Phone:           *accountFull.Mobile,
		EnrolledThrough: "Online Store",
		Enrolled:        true,
		Status:          "active",
		Balance: &models.Balance{
			AvailableBalance: ConvertCentsToDollarPoints((*accountFull.PointsEarned - *accountFull.PointsRedeemed) - *accountFull.PointsExpired),
			LifeTimeBalance:  ConvertCentsToDollarPoints((*accountFull.PointsEarned - *accountFull.PointsRedeemed) - *accountFull.PointsExpired),
		},
		Metadata: accountFull.MapMetadata(),
	}
}

func (accountFull *AccountFull) MapMetadata() map[string]string {
	return map[string]string{
		"groupID":       strconv.Itoa(*accountFull.GroupID),
		"accountNumber": *accountFull.AccNumber,
		"cardNumber":    *accountFull.CardNumber,
	}
}

func ConvertCentsToDollarPoints(amount int) int32 {
	// this is for points
	return int32(amount / 100)
}
