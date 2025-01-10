package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/oolio-group/dynago"
)

type MemberRewardRepository struct {
}

var memberRewardInstance *MemberRewardRepository

func GetMemberRewardRepository() *MemberRewardRepository {
	if memberRewardInstance == nil {
		memberRewardInstance = &MemberRewardRepository{}
	}

	return memberRewardInstance
}

func (r MemberRewardRepository) GetAllMemberRewards(ctx context.Context, memberId string) (*[]models.MemberReward, error) {
	conditions := "pk = :pk AND begins_with(sk, :sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("loyaltymember#%s", memberId)),
		":sk":        dynago.StringValue("rewardrule#"),
		":isClaimed": dynago.BoolValue(false),
		":nullValue": &types.AttributeValueMemberNULL{Value: true},
		":now":       dynago.NumberValue(time.Now().UnixMilli()),
	}

	filter := "isClaimed = :isClaimed AND (attribute_not_exists(expiresAt) OR expiresAt = :nullValue OR expiresAt > :now)"

	var out []models.MemberReward

	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}

	return &out, nil
}

func (r MemberRewardRepository) GetMemberRewardsById(ctx context.Context, memberId string, rewardId string) (*models.MemberReward, error) {
	pk := dynago.StringValue(fmt.Sprintf("loyaltymember#%s", memberId))
	sk := dynago.StringValue(fmt.Sprintf("rewardrule#%s", rewardId))
	var out models.MemberReward
	err, found := db.GetItem(ctx, pk, sk, &out)
	if err != nil || !found {
		return nil, err
	}

	return &out, nil
}

func (r MemberRewardRepository) CreateMemberReward(ctx context.Context, input inputs.CreateMemberReward) (*models.MemberReward, error) {
	pk := dynago.StringValue(fmt.Sprintf("loyaltymember#%s", input.MemberID))
	sk := dynago.StringValue(fmt.Sprintf("rewardrule#%s", input.RewardRuleID))
	now := time.Now().UnixMilli()

	memberReward := &models.MemberReward{
		MemberID:     input.MemberID,
		RewardRuleID: input.RewardRuleID,
		AwardedAt:    now,
		IsClaimed:    false,
		IsActive:     true,
	}

	if err := db.PutItem(ctx, pk, sk, memberReward); err != nil {
		return nil, err
	}

	return memberReward, nil
}

func (r MemberRewardRepository) BatchCreateMembersReward(ctx context.Context, memberRewards []inputs.CreateMemberReward) error {
	now := time.Now().UnixMilli()

	items := make([]dynago.AttributeRecord, len(memberRewards))

	for i, mr := range memberRewards {
		items[i] = map[string]dynago.Attribute{
			"pk":           dynago.StringValue(fmt.Sprintf("loyaltymember#%s", mr.MemberID)),
			"sk":           dynago.StringValue(fmt.Sprintf("rewardrule#%s", mr.RewardRuleID)),
			"memberId":     dynago.StringValue(mr.MemberID),
			"awardedAt":    dynago.NumberValue(now),
			"rewardRuleID": dynago.StringValue(mr.RewardRuleID),
			"isActive":     dynago.BoolValue(true),
			"isClaimed":    dynago.BoolValue(false),
		}
		if mr.ExpiresAt != nil {
			items[i]["expiresAt"] = dynago.NumberValue(*mr.ExpiresAt)
		}
	}

	return db.BatchWriteItems(ctx, items)
}

func (r MemberRewardRepository) UpdateMemberReward(ctx context.Context, memberReward models.MemberReward, input inputs.UpdateMemberReward) (*models.MemberReward, error) {
	memberReward.IsClaimed = input.IsClaimed

	pk := dynago.StringValue(memberReward.Pk)
	sk := dynago.StringValue(memberReward.Sk)

	if err := db.PutItem(ctx, pk, sk, memberReward); err != nil {
		return nil, err
	}

	return &memberReward, nil
}
