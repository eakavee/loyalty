package middlewares

import (
	"context"
	"net/http"
	"oolio/loyalty-management-service/models"
)

func ActivitiesCtx(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// add a channel in the request ctx to batch all activities
		// flushing should happen in the request handler logic afterward
		activities := make(chan *models.Activity, 100) // maximum 100 activities buffer
		ctx := context.WithValue(r.Context(), "activities", activities)
		context.AfterFunc(ctx, func() {
			// close channel on request context cancelled
			close(activities)
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
