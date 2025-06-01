package inputs

type CreateGroupInput struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
}

type UpdateGroupInput struct {
	Name        string `json:"name" validate:"omitempty"`
	Description string `json:"description" validate:"omitempty"`
}
