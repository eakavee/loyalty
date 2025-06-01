package models

import (
	"oolio/loyalty-management-service/constants"
	"regexp"
	"strings"
)

type Member struct {
	BaseModel
	ID               string            `json:"id" dynamodbav:"id"`
	FirstName        string            `json:"firstName" dynamodbav:"firstName"`
	LastName         string            `json:"lastName" dynamodbav:"lastName"`
	DOB              *int64            `json:"dob" dynamodbav:"dob"`
	Email            string            `json:"email" dynamodbav:"email"`
	Phone            string            `json:"phone" dynamodbav:"phone"`
	PreferredAddress *Address          `json:"preferredAddress,omitempty" dynamodbav:"preferredAddress,omitempty"`
	Code             string            `json:"code" dynamodbav:"code,omitempty"`
	EnrolledThrough  string            `json:"enrolledThrough" dynamodbav:"enrolledThrough"`
	EnrolledAt       *int64            `json:"enrolledAt" dynamodbav:"enrolledAt,omitempty"`
	Status           constants.Status  `json:"status" dynamodbav:"status"`
	Balance          *Balance          `json:"balance,omitempty" dynamodbav:"-"`
	CreatedAt        int64             `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt        int64             `json:"updatedAt" dynamodbav:"updatedAt"`
	ExternalId       string            `json:"externalId" dynamodbav:"externalId,omitempty"`
	Searchable       string            `json:"-" dynamodbav:"searchable"`
	Enrolled         bool              `json:"enrolled" dynamodbav:"enrolled"`
	IsDeleted        *bool             `json:"-" dynamodbav:"isDeleted"`
	Preferences      *Preferences      `json:"preferences,omitempty" dynamodbav:"preferences,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty" dynamodbav:"metadata,omitempty"`
	GroupIds         *[]string         `json:"groupIds,omitempty" dynamodbav:"-"`
}

type Balance struct {
	BaseModel
	MemberId         string `json:"-" dynamodbav:"memberId"`
	AvailableBalance int32  `json:"availableBalance" dynamodbav:"availableBalance"`
	LifeTimeBalance  int32  `json:"lifeTimeBalance" dynamodbav:"lifeTimeBalance"`
}

type EstimatedResult struct {
	BalanceChange int32 `json:"balanceChange"`
}

type Address struct {
	Line1            string `json:"line1" dynamodbav:"line1,omitempty"`
	Line2            string `json:"line2" dynamodbav:"line2,omitempty"`
	City             string `json:"city" dynamodbav:"city,omitempty"`
	State            string `json:"state" dynamodbav:"state,omitempty"`
	Suburb           string `json:"suburb" dynamodbav:"suburb,omitempty"`
	PostalCode       string `json:"postalCode" dynamodbav:"postalCode,omitempty"`
	Country          string `json:"country" dynamodbav:"country,omitempty"`
	IsoCountryCode   string `json:"isoCountryCode" dynamodbav:"isoCountryCode,omitempty"`
	ExtraAddressInfo string `json:"extraAddressInfo" dynamodbav:"extraAddressInfo,omitempty"`
}

type Preferences struct {
	MarketingEmails *bool `json:"marketingEmails,omitempty" dynamodbav:"marketingEmails,omitempty"`
}

func (m Member) GetOrgId() string {
	return strings.ReplaceAll(m.Pk, "org#", "")
}

func (m Member) GetName() string {
	if m.FirstName != "" {
		return m.FirstName
	}
	return m.LastName
}

func (m Member) GetFullName() string {
	return strings.TrimSpace(m.FirstName + " " + m.LastName)
}

type PhoneNumber string

func (p PhoneNumber) Format() PhoneNumber {
	// Remove leading 0
	leadingZero := regexp.MustCompile(`^(\+\d{1,3}) 0`)
	cleaned := leadingZero.ReplaceAllString(string(p), "$1 ")
	return PhoneNumber(cleaned)
}

func (p PhoneNumber) Normalize() PhoneNumber {
	// Remove all spaces and leading 0
	leadingZero := regexp.MustCompile(`^(\+\d{1,3}) 0`)
	cleaned := leadingZero.ReplaceAllString(string(p), "$1")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	return PhoneNumber(cleaned)
}

func (p PhoneNumber) ToString() string {
	return string(p)
}
