package models

type BaseModel struct {
	Pk        string  `json:"-" dynamodbav:"pk"`
	Sk        string  `json:"-" dynamodbav:"sk"`
	IsDeleted bool    `json:"-" dynamodbav:"isDeleted,omitempty"`
	Gs1pk     *string `json:"-" dynamodbav:"gs1pk,omitempty"`
	Gs1sk     *string `json:"-" dynamodbav:"gs1sk,omitempty"`
	Gs2pk     *string `json:"-" dynamodbav:"gs2pk,omitempty"`
	Gs2sk     *string `json:"-" dynamodbav:"gs2sk,omitempty"`
	Gs3pk     *string `json:"-" dynamodbav:"gs3pk,omitempty"`
	Gs3sk     *string `json:"-" dynamodbav:"gs3sk,omitempty"`
	Gs4pk     *string `json:"-" dynamodbav:"gs4pk,omitempty"`
	Gs4sk     *string `json:"-" dynamodbav:"gs4sk,omitempty"`
}
