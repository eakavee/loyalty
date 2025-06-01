package inputs

type AssignGroupRequest struct {
	AssignGroup []MemberGroupAssignment `json:"assignGroup" validate:"required,dive"`
	SelectAll   *bool                   `json:"selectAll"`
}

type MemberGroupAssignment struct {
	GroupID  string  `json:"groupId"`
	MemberID *string `json:"memberId"`
}
