package models

import "strings"

type MemberReward struct {
	BaseModel
	MemberID     string `json:"memberId" dynamodbav:"memberId"`
	RewardRuleID string `json:"rewardRuleId" dynamodbav:"rewardRuleId"`
	AwardedAt    int64  `json:"awardedAt" dynamodbav:"awardedAt"`
	ExpiresAt    *int64 `json:"expiresAt" dynamodbav:"expiresAt,omitempty"`
	IsClaimed    bool   `json:"isClaimed" dynamodbav:"isClaimed"`
	IsActive     bool   `json:"isActive" dynamodbav:"isActive"`

	// For pre claimed mark, when on account
	ClaimedOrderID string `json:"claimedOrderId" dynamodbav:"claimedOrderId,omitempty"`
}

// TODO: remove this entirely when the RewardRuleId is removed from production DB
func (m MemberReward) GetRewardRuleId() string {
	if m.RewardRuleID != "" {
		return m.RewardRuleID
	}

	return strings.Replace(m.Sk, "rewardrule#", "", 1)
}
