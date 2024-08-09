package models

type Program struct {
	BaseModel
	Enabled      bool    `json:"enabled" dynamodbav:"enabled"`
	Name         string  `json:"name" dynamodbav:"name"`
	Description  *string `json:"description" dynamodbav:"description"`
	SingularTerm string  `json:"singularTerm" dynamodbav:"singularTerm"`
	PluralTerm   string  `json:"pluralTerm" dynamodbav:"pluralTerm"`
	PageSlug     *string `json:"pageSlug" dynamodbav:"pageSlug"`
}
