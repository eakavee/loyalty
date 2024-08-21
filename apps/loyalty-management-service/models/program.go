package models

import "strings"

type Program struct {
	BaseModel
	Enabled      bool    `json:"enabled" dynamodbav:"enabled"`
	Name         string  `json:"name" dynamodbav:"name"`
	Description  *string `json:"description" dynamodbav:"description"`
	SingularTerm string  `json:"singularTerm" dynamodbav:"singularTerm"`
	PluralTerm   string  `json:"pluralTerm" dynamodbav:"pluralTerm"`
	PageSlug     *string `json:"pageSlug" dynamodbav:"pageSlug"`
	BrandColor   *string `json:"brandColor" dynamodbav:"brandColor"`
	Logo         *string `json:"logo" dynamodbav:"logo"`
}

type ProgramWithId struct {
	Program
	OrgID string `json:"orgId"`
}

func (p Program) GetOrgId() string {
	return strings.ReplaceAll(p.Pk, "org#", "")
}

func (p Program) GetProgramWithOrgId() ProgramWithId {
	return ProgramWithId{
		Program: p,
		OrgID:   p.GetOrgId(),
	}
}
