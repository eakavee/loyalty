package models

type ProgramInfo struct {
	Name         string   `json:"name"`
	Term         string   `json:"term"`
	EarningRules []string `json:"earningRules"`
	Logo         *string  `json:"logo,omitempty"` // Optional logo
}

type WelcomeEmailPayload struct {
	Program   ProgramInfo `json:"program"`
	RewardUrl string      `json:"rewardUrl"`
	MemberId  string      `json:"memberId"`
}

type ProgramRewards struct {
	Logo    *string  `json:"logo,omitempty"` // Optional logo
	Name    string   `json:"name"`
	Rewards []string `json:"rewards"`
}

type UnlockRewardsPayload struct {
	Program   ProgramRewards `json:"program"`
	RewardUrl string         `json:"rewardUrl"`
	MemberId  string         `json:"memberId"`
}

type RewardForSummary struct {
	Name     string   `json:"name"`
	Points   *int32   `json:"points"`
	Location []string `json:"location"`
}

type MemberForSummary struct {
	MemberId string `json:"memberId"`
	Balance  int32  `json:"balance"`
}

type ProgramRewardSummary struct {
	Name    string             `json:"name"`
	Term    string             `json:"term"`
	Logo    *string            `json:"logo,omitempty"` // Optional logo
	Rewards []RewardForSummary `json:"rewards"`        // Optional logo
}

type RewardSummaryPayload struct {
	Program   ProgramRewardSummary `json:"program"`
	RewardUrl string               `json:"rewardUrl"`
	Member    MemberForSummary     `json:"member"`
}

type RewardSummarySmsPayload struct {
	RewardUrl   string  `json:"rewardUrl"`
	ProgramName string  `json:"programName"`
	Name        *string `json:"name"`
}

type MemberForBirthday struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type BirthdayPayload struct {
	Program   ProgramRewards    `json:"program"`
	Member    MemberForBirthday `json:"member"`
	RewardUrl string            `json:"rewardUrl"`
}

type UnlockBirthdayPayload struct {
	BirthdayPayload
	BirthdayMsg string `json:"birthdayMsg"`
}
