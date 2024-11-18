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

type ActivityRepository struct {
}

var activityInstance *ActivityRepository

func GetActivityRepository() *ActivityRepository {
	if activityInstance == nil {
		activityInstance = &ActivityRepository{}
	}
	return activityInstance
}

func (r ActivityRepository) CreateMemberActivities(ctx context.Context, orgId string, memberId string, locationId string, input models.Activity) (*models.Activity, error) {
	activity := r.NewActivity(orgId, memberId, input, locationId)
	pk := dynago.StringValue(activity.Pk)
	sk := dynago.StringValue(activity.Sk)
	if err := db.PutItem(ctx, pk, sk, activity); err != nil {
		return nil, err
	}
	return activity, nil
}

func (ActivityRepository) NewActivity(orgId string, memberId string, input models.Activity, locationId string) *models.Activity {
	id := uuid.New().String()
	now := time.Now().UnixMilli()
	gs1pk := fmt.Sprintf("org#%s#member#%s", orgId, memberId)
	gs1sk := fmt.Sprintf("activity#%d#%s", now, id)

	activity := &models.Activity{
		BaseModel: models.BaseModel{
			Pk: fmt.Sprintf("org#%s", orgId),
			Sk: fmt.Sprintf("activity#%d#%s", now, id),
		},
		ID:            id,
		Action:        string(input.Action),
		OrgId:         orgId,
		LocationId:    locationId,
		MemberId:      memberId,
		BalanceChange: input.BalanceChange,
		Payload:       input.Payload,
		Timestamp:     now,
	}

	activity.Gs1pk = &gs1pk
	activity.Gs1sk = &gs1sk
	return activity
}

func (ActivityRepository) TransactionPutActivities(ctx context.Context, activities []*models.Activity) error {
	putItems := make([]*dynago.TransactPutItemsInput, len(activities))

	for idx, activity := range activities {
		putItems[idx] = &dynago.TransactPutItemsInput{
			PartitionKeyValue: dynago.StringValue(activity.Pk),
			SortKeyValue:      dynago.StringValue(activity.Sk),
			Item:              activity,
		}
	}

	return db.TransactPutItems(ctx, putItems)
}

func (r ActivityRepository) GetMemberActivities(ctx context.Context, orgId string, memberId string, cursor string, limit int32) (*models.CursorPage[models.Activity], error) {
	condition := "gs1pk = :gs1pk AND begins_with(gs1sk, :gs1sk)"
	values := map[string]dynago.Attribute{
		":gs1pk": dynago.StringValue(fmt.Sprintf("org#%s#member#%s", orgId, memberId)),
		":gs1sk": dynago.StringValue("activity#"),
	}

	type MemberActivityCursor struct {
		Pk    string `dynamodbav:"pk,omitempty"`
		Sk    string `dynamodbav:"sk,omitempty"`
		Gs1Pk string `dynamodbav:"gs1pk"`
		Gs1Sk string `dynamodbav:"gs1sk"`
	}

	var out []models.Activity

	opts := []dynago.QueryOptions{
		dynago.WithIndex("gsi1"),
		dynago.WithLimit(limit),
		dynago.SortByAsc(false),
	}

	if len(cursor) > 0 {
		cursorKey, _ := pagination.Decode[MemberActivityCursor](cursor)
		opts = append(opts, dynago.WithCursorKey(cursorKey))
	}

	nextCursor, err := db.Query(ctx, condition, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	encodedCursor, _ := pagination.Encode[MemberActivityCursor](nextCursor)
	result := &models.CursorPage[models.Activity]{
		NextCursor: encodedCursor,
		Limit:      limit,
		Items:      out,
	}

	return result, nil
}
