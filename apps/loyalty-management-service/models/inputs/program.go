package inputs

type CreateProgramInput struct {
	Enabled      bool    `json:"enabled,omitempty" validate:"required"`
	Name         string  `json:"name,omitempty" validate:"required"`
	Description  *string `json:"description,omitempty"`
	SingularTerm string  `json:"singularTerm,omitempty" validate:"required"`
	PluralTerm   string  `json:"pluralTerm,omitempty" validate:"required"`
}

type UpdateProgramInput struct {
	Enabled      *bool   `json:"enabled,omitempty"`
	Name         string  `json:"name,omitempty" validate:"required"`
	Description  *string `json:"description,omitempty"`
	SingularTerm string  `json:"singularTerm,omitempty"`
	PluralTerm   string  `json:"pluralTerm,omitempty"`
	PageSlug     *string `json:"pageSlug,omitempty" validate:"omitempty,pageslug"`
	BrandColor   *string `json:"brandColor,omitempty"`
	Logo         *string `json:"logo,omitempty"` // TODO: validation to enforce base64 data URL
}
