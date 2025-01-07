package models

import "strings"

type Org struct {
	BaseModel
	Name    string `json:"name" dynamodbav:"name"`
	Enabled bool   `json:"enabled" dynamodbav:"enabled"`
}

func (p Org) GetOrgId() string {
	return strings.ReplaceAll(p.Pk, "org#", "")
}
