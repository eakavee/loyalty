package models

type ApplePass struct {
	BaseModel
	PassTypeIdentifier string `json:"passTypeIdentifier" dynamodbav:"passTypeIdentifier"`
	SerialNumber       string `json:"serialNumber" dynamodbav:"serialNumber"`
	UpdatedAt          int64  `json:"updatedAt" dynamodbav:"updatedAt"`
}

type ApplePassDevice struct {
	BaseModel
	AuthenticationToken     string   `json:"authenticationToken" dynamodbav:"authenticationToken"`
	DeviceLibraryIdentifier string   `json:"deviceLibraryIdentifier" dynamodbav:"deviceLibraryIdentifier"`
	PushToken               string   `json:"pushToken" dynamodbav:"pushToken"`
	LinkedPass              []string `json:"-" dynamodbav:"linkedPass"`
}

type SerialNumbers struct {
	SerialNumbers []string `json:"serialNumbers"`
	LastUpdated   string   `json:"lastUpdated"`
}
