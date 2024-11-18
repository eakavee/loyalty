package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"oolio/loyalty-management-service/handlers"
	"oolio/loyalty-management-service/middlewares"
	applewallets "oolio/loyalty-management-service/routes/appleWallets"
	earningrules "oolio/loyalty-management-service/routes/earningRules"
	"oolio/loyalty-management-service/routes/events"
	googlewallets "oolio/loyalty-management-service/routes/googleWallets"
	"oolio/loyalty-management-service/routes/members"
	"oolio/loyalty-management-service/routes/programs"
	rewardrules "oolio/loyalty-management-service/routes/rewardRules"
	"os"
	"os/signal"
	"syscall"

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
	r.Use(middlewares.ActivitiesCtx)

	r.Get("/metrics", handlers.Metrics)
	// Note: split different routes into separate files for route management
	r.Route("/organization/{orgId}/members", members.Routes)
	r.Route("/organization/{orgId}/program", programs.Routes)
	r.Route("/organization/{orgId}/earning-rule", earningrules.Routes)
	r.Route("/organization/{orgId}/reward-rule", rewardrules.Routes)
	r.Route("/events/members", events.Routes)
	r.Route("/apple-wallet/organization/{orgId}/members/{memberId}/v1", applewallets.Routes)
	r.Route("/google-wallet/organization/{orgId}", googlewallets.Routes)

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: r,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()

		log.Println("SIGTERM received. Gracefully shutting down server")
		if err := httpServer.Shutdown(ctx); err != nil {
			log.Fatal(err)
		}
	}()

	fmt.Println("⚡ listening on: ", port)

	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
