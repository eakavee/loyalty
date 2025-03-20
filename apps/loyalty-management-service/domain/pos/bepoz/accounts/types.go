package accounts

import (
	"encoding/xml"
)

type BepozConfig struct {
	Url                   string
	Mac                   string
	MemberAccountGroupId  string
	MemberAccountTemplate string
	MemberAccountPrefix   string
	GuestAccountGroupId   string
	GuestAccountTemplate  string
	GuestAccountPrefix    string
}

// AccountResponse represents the common outer XML header
type AccountResponse struct {
	XMLName xml.Name `xml:"Header"`
	ReqType *string  `xml:"ReqType"`
	XMLData *string  `xml:"XMLData,omitempty"`

	Data1     *string `xml:"Data1,omitempty"`
	Data2     *string `xml:"Data2,omitempty"`
	TimeStamp *string `xml:"TimeStamp,omitempty"`
	Execution *string `xml:"Execution,omitempty"`
	ClassName *string `xml:"ClassName,omitempty"`
}

// AccountFull represents the XML data structure for AccountFind and AccountFullGet responses
type AccountFull struct {
	XMLName             xml.Name `xml:"AccountFull"`
	AccountID           int      `xml:"AccountID"`
	AccNumber           *string  `xml:"AccNumber,omitempty"`
	CardNumber          *string  `xml:"CardNumber,omitempty"`
	GroupID             *int     `xml:"GroupID,omitempty"`
	IsGroup             bool     `xml:"IsGroup"`
	AccountType         *int     `xml:"AccountType,omitempty"`
	Title               *string  `xml:"Title,omitempty"`
	FirstName           *string  `xml:"FirstName,omitempty"`
	LastName            *string  `xml:"LastName,omitempty"`
	Status              *int     `xml:"Status,omitempty"`
	DateTimeCreated     string   `xml:"DateTimeCreated"` // eg. 2024-12-05T08:15:30+11:00 (RFC3339 format adjusted to store's timezone)
	DateTimeExpiry      *string  `xml:"DateTimeExpiry,omitempty"`
	DateUpdated         *string  `xml:"DateUpdated,omitempty"`
	DateBirth           *string  `xml:"DateBirth,omitempty"`
	DateTimeJoined      *string  `xml:"DateTimeJoined,omitempty"`
	DateTimeLastRenewed *string  `xml:"DateTimeLastRenewed,omitempty"`
	DateTimeNextRenewal *string  `xml:"DateTimeNextRenewal,omitempty"`
	Gender              *int     `xml:"Gender,omitempty"`
	DoNotPost           bool     `xml:"DoNotPost"`
	DoNotEmail          bool     `xml:"DoNotEmail"`
	DoNotSMS            bool     `xml:"DoNotSMS"`
	DoNotPhone          bool     `xml:"DoNotPhone"`
	ExportCode1         *string  `xml:"ExportCode1,omitempty"`
	ExportCode2         *string  `xml:"ExportCode2,omitempty"`
	CreditLimit         *float64 `xml:"CreditLimit,omitempty"`
	StopCredit          bool     `xml:"StopCredit"`
	CashOnly            bool     `xml:"CashOnly"`
	ChargeOnly          bool     `xml:"ChargeOnly"`
	UseCaLinkPoints     bool     `xml:"UseCaLinkPoints"`
	UseCaLinkBalance    bool     `xml:"UseCaLinkBalance"`
	UseGroupSettings    bool     `xml:"UseGroupSettings"`
	OtherName           *string  `xml:"OtherName,omitempty"`
	Street1             *string  `xml:"Street1,omitempty"`
	Street2             *string  `xml:"Street2,omitempty"`
	Street3             *string  `xml:"Street3,omitempty"`
	City                *string  `xml:"City,omitempty"`
	State               *string  `xml:"State,omitempty"`
	Country             *string  `xml:"Country,omitempty"`
	Mobile              *string  `xml:"Mobile,omitempty"`
	Email1st            *string  `xml:"Email1st,omitempty"`
	Email2nd            *string  `xml:"Email2nd,omitempty"`
	PointsEarned        *int     `xml:"PointsEarned,omitempty"`
	PointsRedeemed      *int     `xml:"PointsRedeemed,omitempty"`
	PointsExpired       *int     `xml:"PointsExpired,omitempty"`
	AccountBalance      *float64 `xml:"AccountBalance,omitempty"`
	GrossTurnover       *float64 `xml:"GrossTurnover,omitempty"`
	NettTurnover        *float64 `xml:"NettTurnover,omitempty"`
	CurrentDisc         *float64 `xml:"CurrentDisc,omitempty"`
	CountVisits         *int     `xml:"CountVisits,omitempty"`
	PointsEarn          bool     `xml:"PointsEarn"`
	PointsRedeem        bool     `xml:"PointsRedeem"`
	PricingPercent      *float64 `xml:"PricingPercent,omitempty"`
	PointsPercent       *int     `xml:"PointsPercent,omitempty"`
	RedeemPercent       *float64 `xml:"RedeemPercent,omitempty"`
	MembershipID        *int     `xml:"MembershipID,omitempty"`
}

type AccBalance struct {
	XMLName        xml.Name `xml:"AccBalance"`
	AccountID      int      `xml:"AccountID"`
	AccNumber      *string  `xml:"AccNumber,omitempty"`
	CardNumber     *string  `xml:"CardNumber,omitempty"`
	Title          *string  `xml:"Title,omitempty"`
	FirstName      *string  `xml:"FirstName,omitempty"`
	LastName       *string  `xml:"LastName,omitempty"`
	PointBalance   *int     `xml:"PointBalance,omitempty"`
	AccountBalance *float64 `xml:"AccountBalance,omitempty"`
}
