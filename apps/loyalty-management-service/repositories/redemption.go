package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-management-service/models"
	"time"

	"github.com/google/uuid"
	"github.com/oolio-group/dynago"
	"github.com/oolio-group/dynago/pagination"
)

type RedemptionRepository struct{}

var repo *RedemptionRepository

func GetRedemptionRepository() *RedemptionRepository {
	if repo == nil {
		repo = &RedemptionRepository{}
	}
	return repo
}

func (r RedemptionRepository) GetMemberRedemptions(ctx context.Context, orgId string, memberId string, cursor string, limit int32) (*models.CursorPage[models.Redemption], error) {
	condition := "gs1pk = :gs1pk AND begins_with(gs1sk, :gs1sk)"
	values := map[string]dynago.Attribute{
		":gs1pk": dynago.StringValue(fmt.Sprintf("org#%s#member#%s", orgId, memberId)),
		":gs1sk": dynago.StringValue("redemption#"),
	}

	type RedemptionCursor struct {
		Pk    string `dynamodbav:"pk"`
		Sk    string `dynamodbav:"sk"`
		Gs1Pk string `dynamodbav:"gs1pk"`
		Gs1Sk string `dynamodbav:"gs1sk"`
	}
	opts := []dynago.QueryOptions{
		dynago.WithIndex("gsi1"),
		dynago.WithLimit(limit),
	}
	if len(cursor) > 0 {
		cursorKey, _ := pagination.Decode[RedemptionCursor](cursor)
		opts = append(opts, dynago.WithCursorKey(cursorKey))
	}
	var out []models.Redemption
	nextCursor, err := db.Query(ctx, condition, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	encodedCursor, _ := pagination.Encode[RedemptionCursor](nextCursor)
	result := &models.CursorPage[models.Redemption]{
		NextCursor: encodedCursor,
		Limit:      limit,
		Items:      out,
	}
	return result, nil
}

func (r RedemptionRepository) GetRedemptionsByOrderId(ctx context.Context, orgId string, memberId string, orderId string) ([]models.Redemption, error) {
	condition := "gs2pk = :gs2pk AND begins_with(gs2sk, :gs2sk)"
	values := map[string]dynago.Attribute{
		":gs2pk": dynago.StringValue(fmt.Sprintf("org#%s#member#%s#order#%s", orgId, memberId, orderId)),
		":gs2sk": dynago.StringValue("redemption#"),
	}
	var out []models.Redemption
	if _, err := db.Query(ctx, condition, values, &out, dynago.WithIndex("gsi2")); err != nil {
		return nil, err
	}

	return out, nil
}

func (r RedemptionRepository) SaveRedemptions(ctx context.Context, orgId string, memberId string, orderId string, redemptions []models.Redemption) ([]models.Redemption, error) {
	putItems := make([]*dynago.TransactPutItemsInput, len(redemptions))
	now := time.Now().UnixMilli()
	for idx, redemption := range redemptions {
		// in case we have to perform any operation on a single redemption
		if len(redemption.Id) == 0 {
			id := uuid.New()
			redemption.Id = id.String()
		}
		sk := fmt.Sprintf("redemption#%d#%s", now, redemption.Id)
		// Query by member ID
		gs1pk := fmt.Sprintf("org#%s#member#%s", orgId, memberId)
		// Query by order ID
		gs2pk := fmt.Sprintf("org#%s#member#%s#order#%s", orgId, memberId, orderId)
		gs3 := fmt.Sprintf("redemption#%s", redemption.Id)

		redemption.Gs1pk = &gs1pk
		redemption.Gs1sk = &sk
		redemption.Gs2pk = &gs2pk
		redemption.Gs2sk = &sk
		redemption.Gs3pk = &gs3
		redemption.Gs3sk = &gs3

		redemption.Timestamp = now

		putItems[idx] = &dynago.TransactPutItemsInput{
			PartitionKeyValue: dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
			SortKeyValue:      dynago.StringValue(sk),
			Item:              redemption,
		}
		redemptions[idx] = redemption
	}

	if err := db.TransactPutItems(ctx, putItems); err != nil {
		return nil, err
	}

	return redemptions, nil
}
