package core

import (
	"context"
	"encoding/json"
	"log"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/repositories"
)

func MemberActivities(ctx context.Context, orgId string, memberId string, locationId string, memberActivity models.Activity) error {
	activityRepo := repositories.GetActivityRepository()
	activity, err := activityRepo.CreateMemberActivities(ctx, orgId, memberId, locationId, memberActivity)

	if err != nil {
		log.Printf("Error creating member activity: %s", err.Error())
		return err
	}

	activityJSON, err := json.Marshal(activity)
	if err != nil {
		log.Printf("Error marshalling activity to JSON: %s", err.Error())
		return err
	}
	log.Printf("Member Activity: %s", string(activityJSON))

	return nil
}
