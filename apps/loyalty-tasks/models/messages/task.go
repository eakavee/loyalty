package messages

type BirthdayRange struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"`
}

type EventData struct {
	OrgId         string         `json:"org_id"`
	MemberId      *string        `json:"member_id,omitempty"`
	EventType     string         `json:"event_type"`
	BirthdayRange *BirthdayRange `json:"birthday_range,omitempty"`
}
