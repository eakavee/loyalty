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
		":isActive":  dynago.BoolValue(false),
		":nullValue": &types.AttributeValueMemberNULL{Value: true},
		":now":       dynago.NumberValue(time.Now().UnixMilli()),
	}

	filter := `isClaimed = :isClaimed AND isActive <> :isActive
    AND (attribute_not_exists(awardedAt) OR awardedAt = :nullValue OR awardedAt <= :now)
    AND (attribute_not_exists(expiresAt) OR expiresAt = :nullValue OR expiresAt > :now)`

	var out []models.MemberReward

	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}

	return &out, nil
}

func (r MemberRewardRepository) GetAllMemberRewardsClaimedByOrder(ctx context.Context, memberId string, orderId string) (*[]models.MemberReward, error) {
	conditions := "pk = :pk AND begins_with(sk, :sk)"
	values := map[string]dynago.Attribute{
		":pk":             dynago.StringValue(fmt.Sprintf("loyaltymember#%s", memberId)),
		":sk":             dynago.StringValue("rewardrule#"),
		":isClaimed":      dynago.BoolValue(true),
		":isActive":       dynago.BoolValue(false),
		":claimedOrderId": dynago.StringValue(orderId),
		":nullValue":      &types.AttributeValueMemberNULL{Value: true},
		":now":            dynago.NumberValue(time.Now().UnixMilli()),
	}

	filter := `isClaimed = :isClaimed AND isActive <> :isActive AND claimedOrderId = :claimedOrderId
    AND (attribute_not_exists(awardedAt) OR awardedAt = :nullValue OR awardedAt <= :now)
    AND (attribute_not_exists(expiresAt) OR expiresAt = :nullValue OR expiresAt > :now)`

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

	if input.ExpiresAt != nil {
		memberReward.ExpiresAt = input.ExpiresAt
	}

	if input.AwardedAt != nil {
		memberReward.AwardedAt = *input.AwardedAt
	} else {
		input.AwardedAt = &now
	}

	if err := db.PutItem(ctx, pk, sk, memberReward); err != nil {
		return nil, err
	}

	return memberReward, nil
}

func (r MemberRewardRepository) UpdateMemberReward(ctx context.Context, memberReward models.MemberReward, input inputs.UpdateMemberReward) (*models.MemberReward, error) {
	memberReward.IsClaimed = input.IsClaimed
	memberReward.IsActive = input.IsActive

	// Empty means not pre claimed
	memberReward.ClaimedOrderID = input.ClaimedOrderID

	pk := dynago.StringValue(memberReward.Pk)
	sk := dynago.StringValue(memberReward.Sk)

	if err := db.PutItem(ctx, pk, sk, memberReward); err != nil {
		return nil, err
	}

	return &memberReward, nil
}
