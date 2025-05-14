package accounts

import (
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"oolio/loyalty-management-service/domain/pos/bepoz"
	oomResponse "oolio/loyalty-management-service/models/res"
	"strings"
	"time"
)

// Get account details from Bepoz.
//
// Parameters:
// - mobile: Search by mobile number (leave empty to search by email)
// - email: Search by email address
//
// Returns:
// - AccountFull: Includes all account details.
func Get(config oomResponse.PosConnectionSettings, mobile *string, email *string) (AccountFull, error) {
	field := ""
	value := ""

	if email != nil {
		field = "Data1"
		value = *email
	} else if mobile != nil {
		field = "Data2"
		value = *mobile
	}

	request := fmt.Sprintf(
		`<Header>
			<ReqType>AccountFind</ReqType>
			<%s>%s</%s>
		</Header>`, field, value, field)

	response, err := send("account", request, config)

	if err != nil {
		return AccountFull{}, err
	}

	return response.(AccountFull), nil
}

// Get full account details from Bepoz by account ID, similar to AccountFind but used mainly when AccountID is known.
//
// Parameters:
// - accountId: Bepoz Account ID of the account
//
// Returns:
// - AccountFull: Includes all account details.
func FullGet(config oomResponse.PosConnectionSettings, accountId int) (AccountFull, error) {
	request := fmt.Sprintf(
		`<Header>
			<ReqType>AccountFullGet</ReqType>
			<Data1>%d</Data1>
		</Header>`, accountId)

	response, err := send("account", request, config)

	if err != nil {
		return AccountFull{}, err
	}

	return response.(AccountFull), nil
}

// Get account balance from Bepoz.
//
// Parameters:
// - accountId: Bepoz Account ID of the account
// - useCALink: Set to true if you want to retrieve CALink points
//
// Returns:
// - AccBalance: Account balance struct including points and account credit balance
func GetBalance(config oomResponse.PosConnectionSettings, accountId int, useCALink bool) (AccBalance, error) {
	request := fmt.Sprintf(
		`<Header>
			<ReqType>AccBalanceGet</ReqType>
			<Data1>%d</Data1>
			<Data6>%t</Data6>
		</Header>`, accountId, useCALink)

	response, err := send("balance", request, config)

	if err != nil {
		return AccBalance{}, err
	}

	return response.(AccBalance), nil
}

func generateRange(prefix string, length int) string {
	// Pad the prefix to the supplied length with zeros on the right
	minRange := prefix + strings.Repeat("0", length-len(prefix))
	// Pad the prefix to the supplied length with nines on the right
	maxRange := prefix + strings.Repeat("9", length-len(prefix))
	// Return the range as a comma-separated string
	return minRange + "," + maxRange
}

// Creates a new account in Bepoz.
//
// Parameters:
// - accountFull: AccountFull struct containing account details (FirstName, LastName, Email1st, Mobile)
// - settings: Account settings struct containing account settings (Account Template, Range, Length, GroupID, UseGroupSettings, DoNotEmail, DoNotSMS)
//
// Returns:
// - AccountFull: Provides all the account details of the created account.
func Create(config oomResponse.PosConnectionSettings, accountFull AccountFull, mode string) (AccountFull, error) {
	prefix := config.MemberAccountPrefix
	if mode == "guest" {
		prefix = config.GuestAccountPrefix
	}

	rangeLength := len(config.GuestAccountTemplate)
	rangeStr := generateRange(prefix, rangeLength)

	request := fmt.Sprintf(
		`<Header>
			<ReqType>CreateAccount</ReqType>
			<Data1>%s</Data1>
			<Data2>1</Data2>
			<Data3>%d</Data3>
			<Data4>%s</Data4>
			<Data5>1</Data5>
			<Data6>1</Data6>
			<ClassName>AccountFull</ClassName>
			<XMLData>
				&lt;AccountFull>
					&lt;FirstName&gt;%s&lt;/FirstName&gt;
					&lt;LastName&gt;%s&lt;/LastName&gt;
					&lt;Email1st&gt;%s&lt;/Email1st&gt;
					&lt;Mobile&gt;%s&lt;/Mobile&gt;
					&lt;GroupID&gt;%d&lt;/GroupID&gt;
					&lt;UseGroupSettings&gt;true&lt;/UseGroupSettings&gt;
					&lt;DoNotEmail&gt;true&lt;/DoNotEmail&gt;
					&lt;DoNotSMS&gt;true&lt;/DoNotSMS&gt;
					&lt;AccountID&gt;0&lt;/AccountID&gt;
				&lt;/AccountFull&gt;
			</XMLData>
		</Header>`, config.GuestAccountTemplate, rangeLength, rangeStr, *accountFull.FirstName, *accountFull.LastName, *accountFull.Email1st, *accountFull.Mobile, *accountFull.GroupID)

	response, err := send("account", request, config)

	if err != nil {
		return AccountFull{}, err
	}

	return response.(AccountFull), nil
}

// Update a new account in Bepoz.
//
// Parameters:
// - accountFull: AccountFull struct containing account details (FirstName, LastName, Email1st, Mobile)
// - settings: Account settings struct containing account settings (Account Template, Range, Length, GroupID, UseGroupSettings, DoNotEmail, DoNotSMS)
//
// Returns:
// - AccountFull: Provides all the account details of the created account.
func Update(config oomResponse.PosConnectionSettings, accountFull AccountFull) (AccountFull, error) {
	request := fmt.Sprintf(
		`<Header>
			<ReqType>UpdateAccount</ReqType>
			<Data1>%s</Data1>
			<Data2>0</Data2>
			<Data3></Data3>
			<Data4></Data4>
			<Data5></Data5>
			<Data6></Data6>
			<ClassName>AccountFull</ClassName>
			<XMLData>
				&lt;AccountFull>
					&lt;FirstName&gt;%s&lt;/FirstName&gt;
					&lt;LastName&gt;%s&lt;/LastName&gt;
					&lt;Email1st&gt;%s&lt;/Email1st&gt;
					&lt;Mobile&gt;%s&lt;/Mobile&gt;
					&lt;GroupID&gt;%d&lt;/GroupID&gt;
					&lt;UseGroupSettings&gt;true&lt;/UseGroupSettings&gt;
					&lt;DoNotEmail&gt;true&lt;/DoNotEmail&gt;
					&lt;DoNotSMS&gt;true&lt;/DoNotSMS&gt;
					&lt;AccountID&gt;%d&lt;/AccountID&gt;
				&lt;/AccountFull&gt;
			</XMLData>
		</Header>`, config.MemberAccountTemplate, *accountFull.FirstName, *accountFull.LastName, *accountFull.Email1st, *accountFull.Mobile, *accountFull.GroupID, accountFull.AccountID)

	response, err := send("account", request, config)

	if err != nil {
		return AccountFull{}, err
	}

	return response.(AccountFull), nil
}

func send(classType string, request string, config oomResponse.PosConnectionSettings) (interface{}, error) {
	url := config.ApiUrl
	mac := config.MacKey

	response, err := bepoz.Request(request, 45*time.Second, url, mac)
	if err != nil {
		slog.Error("Failed while sending request to bepoz: ", slog.Any("error", err))
		return AccountFull{}, err
	}

	slog.Info("                                                          ------- Request -------")
	slog.Warn(request)
	slog.Info("                                                          ------- Response ------")
	slog.Warn(response)

	var header AccountResponse
	if err := xml.Unmarshal([]byte(response), &header); err != nil {
		slog.Error("Error while unmarshaling response from Bepoz: ", slog.Any("error", err))
		return AccountResponse{}, err
	}

	if *header.ReqType == "ERROR" || *header.ReqType == "Error" {
		return AccountResponse{}, errors.New(*header.Data1)
	}

	var decodedXMLData string
	if header.XMLData == nil {
		if *header.Data2 == "No account found" {
			return AccountResponse{}, errors.New("account not found")
		}

		return AccountResponse{}, errors.New("unknown error")
	}

	decodedXMLData = html.UnescapeString(*header.XMLData)

	if classType == "account" {
		// Map response to AccountResponse struct
		var accountFull AccountFull
		if err := xml.Unmarshal([]byte(decodedXMLData), &accountFull); err != nil {
			slog.Error("Error while unmarshaling response from Bepoz: ", slog.Any("error", err))
			return AccountFull{}, err
		}

		return accountFull, nil
	} else {
		var accBalance AccBalance
		if err := xml.Unmarshal([]byte(decodedXMLData), &accBalance); err != nil {
			slog.Error("Error while unmarshaling response from Bepoz: ", slog.Any("error", err))
			return AccBalance{}, err
		}

		return accBalance, nil
	}

}
