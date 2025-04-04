package accounts

import (
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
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
			"availableBalance": accountFull.AccountBalance,
			"lifetimeBalance":  accountFull.AccountBalance,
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
		AvailableBalance: int32(*accBalance.PointBalance),
		LifeTimeBalance:  int32(*accBalance.PointBalance),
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
			AvailableBalance: int32(*accountFull.AccountBalance),
			LifeTimeBalance:  int32(*accountFull.AccountBalance),
		},
		Metadata: map[string]string{
			"groupID":       strconv.Itoa(*accountFull.GroupID),
			"accountNumber": *accountFull.AccNumber,
			"cardNumber":    *accountFull.CardNumber,
		},
	}
}

func (accountFull *AccountFull) MapMemberInput() inputs.CreateCustomerInput {
	return inputs.CreateCustomerInput{
		FirstName:       *accountFull.FirstName,
		LastName:        *accountFull.LastName,
		Email:           *accountFull.Email1st,
		Phone:           *accountFull.Mobile,
		EnrolledThrough: "Online Store",
		ExternalId:      strconv.Itoa(accountFull.AccountID),
		Metadata: &map[string]string{
			"groupID":       strconv.Itoa(*accountFull.GroupID),
			"accountNumber": *accountFull.AccNumber,
			"cardNumber":    *accountFull.CardNumber,
		},
	}
}
