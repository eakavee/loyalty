package core

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/repositories"
)

func MemberActivities(ctx context.Context, orgId string, memberId string, locationId string, memberActivity models.Activity) error {
	activityRepo := repositories.GetActivityRepository()
	activity, err := activityRepo.CreateMemberActivities(ctx, orgId, memberId, locationId, memberActivity)

	if err != nil {
		slog.Info("Error creating member activity:", "error", err.Error())
		return err
	}

	activityJSON, err := json.Marshal(activity)
	if err != nil {
		slog.Info("Error marshalling activity to JSON:", "error", err.Error())
		return err
	}
	slog.Info("Member Activity: ", "Activity", string(activityJSON))

	return nil
}

func BatchActivityToCtx(ctx context.Context, orgId string, memberId string, locationId string, memberActivity models.Activity) error {
	activityRepo := repositories.GetActivityRepository()
	activity := activityRepo.NewActivity(orgId, memberId, memberActivity, locationId)

	activitiesChan, ok := ctx.Value("activities").(chan *models.Activity)
	if !ok {
		return errors.New("failed to retrieve activity channel")
	}
	activitiesChan <- activity

	return nil
}

func PersistActivitiesFromCtx(ctx context.Context) error {
	activitiesChan := ctx.Value("activities").(chan *models.Activity)
	if len(activitiesChan) > 0 {
		slog.Info("Flushing activities from context", "length", len(activitiesChan))
		activityRepo := repositories.GetActivityRepository()
		activities := make([]*models.Activity, 0)

		for activity := range activitiesChan {
			activities = append(activities, activity)
		}
		err := activityRepo.TransactionPutActivities(context.TODO(), activities)

		if err != nil {
			slog.Error("Error persisting activities", "error", err)
		}
	}
	return nil
}

func EnsureActivitiesCtx(ctx context.Context) context.Context {
	// Check if activities channel already exists using the typed key
	if _, ok := ctx.Value("activities").(chan *models.Activity); ok {
		return ctx // Already has activities channel
	}
	//TODO: buffer the channel just as many as we need
	activities := make(chan *models.Activity, 100)
	ctx = context.WithValue(ctx, "activities", activities)
	context.AfterFunc(ctx, func() {
		close(activities)
	})
	return ctx
}
