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
