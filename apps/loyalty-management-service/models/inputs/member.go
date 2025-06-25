package inputs

import "oolio/loyalty-management-service/models"

type CreateCustomerInput struct {
	FirstName        string             `json:"firstName" validate:"required_without_all=Phone Email LastName,omitempty"`
	LastName         string             `json:"lastName" validate:"required_without_all=Phone Email FirstName,omitempty"`
	DOB              *int64             `json:"dob"`
	Email            string             `json:"email" validate:"required_without_all=Phone FirstName LastName,omitempty,email"`
	Phone            string             `json:"phone" validate:"required_without_all=Email FirstName LastName,omitempty"`
	Code             string             `json:"code"`
	EnrolledThrough  string             `json:"enrolledThrough" validate:"omitempty,oneof=BACK_OFFICE POS MPOS Kiosk CDS 'Online Store' 'Loyalty App'"`
	ExternalId       string             `json:"externalId"`
	PreferredAddress *models.Address    `json:"preferredAddress,omitempty"`
	Enrolled         *bool              `json:"enrolled"`
	Metadata         *map[string]string `json:"metadata,omitempty"`
}

type UpdateCustomerInput struct {
	FirstName        *string             `json:"firstName,omitempty"`
	LastName         *string             `json:"lastName,omitempty"`
	DOB              *int64              `json:"dob,omitempty"`
	Email            *string             `json:"email,omitempty" validate:"omitempty,eq=|email"`
	Phone            *string             `json:"phone,omitempty"`
	Code             *string             `json:"code,omitempty"`
	ExternalId       *string             `json:"externalId,omitempty"`
	PreferredAddress *models.Address     `json:"preferredAddress,omitempty"`
	Preferences      *models.Preferences `json:"preferences,omitempty"`
	Metadata         *map[string]string  `json:"metadata,omitempty"`
	Enrolled         *bool               `json:"enrolled"`
}

type BulkGetMembers struct {
	Ids []string `json:"ids"`
}

type EnrollCustomerInput struct {
	EnrolledThrough string `json:"enrolledThrough" validate:"required_if=Enrolled true,omitempty,oneof=BACK_OFFICE POS MPOS Kiosk CDS 'Online Store' 'Loyalty App'"`
	Enrolled        bool   `json:"enrolled"`
}

type UpdatePoints struct {
	Points *int32 `json:"points" validate:"required"`
}

type ExportCustomersInput struct {
	Groups              *[]string `json:"groups,omitempty"`
	CustomerType        *string   `json:"customerType,omitempty"`
	MarketingSubscriber *bool     `json:"marketingSubscriber,omitempty"`
	EnrollmentSource    *string   `json:"enrollmentSource,omitempty"`
}
