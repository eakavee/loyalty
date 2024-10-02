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

type ApplePassFields struct {
	LogoText            *string            `json:"logoText"`
	Description         *string            `json:"description,omitempty"`
	FormatVersion       int                `json:"formatVersion"`
	OrganizationName    string             `json:"organizationName"`
	PassTypeIdentifier  string             `json:"passTypeIdentifier"`
	SerialNumber        string             `json:"serialNumber"`
	TeamIdentifier      string             `json:"teamIdentifier"`
	BackgroundColor     *string            `json:"backgroundColor,omitempty"`
	LabelColor          *string            `json:"labelColor,omitempty"`
	ForegroundColor     *string            `json:"foregroundColor,omitempty"`
	Generic             Generic            `json:"generic"`
	Barcode             Barcode            `json:"barcode"`
	RelevantDate        *string            `json:"relevantDate,omitempty"`
	WebServiceURL       string             `json:"webServiceURL,omitempty"`
	AuthenticationToken string             `json:"authenticationToken,omitempty"`
	UserInfo            *map[string]string `json:"userInfo,omitempty"`
}

type Generic struct {
	HeaderFields    *[]Field `json:"headerFields,omitempty"`
	SecondaryFields []Field  `json:"secondaryFields,omitempty"`
	AuxiliaryFields []Field  `json:"auxiliaryFields,omitempty"`
	BackFields      []Field  `json:"backFields,omitempty"`
}

type Field struct {
	Key             string      `json:"key"`
	Label           string      `json:"label"`
	Value           interface{} `json:"value"`
	AttributedValue interface{} `json:"attributedValue,omitempty"`
	TextAlignment   *string     `json:"textAlignment,omitempty"`
	ChangeMessage   string      `json:"changeMessage,omitempty"`
}

type Barcode struct {
	Format          string  `json:"format"`
	Message         string  `json:"message"`
	MessageEncoding string  `json:"messageEncoding"`
	AltText         *string `json:"altText,omitempty"`
}
