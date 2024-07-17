package main

import (
	"fmt"
	"net/http"
	"oolio/loyalty-management-service/handlers"
	earningrules "oolio/loyalty-management-service/routes/earningRules"
	"oolio/loyalty-management-service/routes/events"
	"oolio/loyalty-management-service/routes/members"
	"oolio/loyalty-management-service/routes/programs"
	rewardrules "oolio/loyalty-management-service/routes/rewardRules"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	port := os.Getenv("PORT")

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Heartbeat("/health"))
	r.Use(middleware.Recoverer)
	r.Use(middleware.StripSlashes)

	r.Get("/metrics", handlers.Metrics)
	// Note: split different routes into separate files for route management
	r.Route("/organization/{orgId}/members", members.Routes)
	r.Route("/organization/{orgId}/program", programs.Routes)
	r.Route("/organization/{orgId}/earning-rule", earningrules.Routes)
	r.Route("/organization/{orgId}/reward-rule", rewardrules.Routes)
	r.Route("/events/members", events.Routes)

	fmt.Println("⚡ listening on: ", port)

	err := http.ListenAndServe(fmt.Sprintf(":%s", port), r)
	if err != nil {
		panic(err)
	}
}
