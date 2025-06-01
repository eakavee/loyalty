package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"oolio/loyalty-management-service/analytics"
	"oolio/loyalty-management-service/eventbroker"
	"oolio/loyalty-management-service/handlers"
	"oolio/loyalty-management-service/middlewares"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/providers/bepoz"
	"oolio/loyalty-management-service/providers/oolio"
	applewallets "oolio/loyalty-management-service/routes/appleWallets"
	authotp "oolio/loyalty-management-service/routes/authOtp"
	earningrules "oolio/loyalty-management-service/routes/earningRules"
	"oolio/loyalty-management-service/routes/events"
	googlewallets "oolio/loyalty-management-service/routes/googleWallets"
	"oolio/loyalty-management-service/routes/groups"
	"oolio/loyalty-management-service/routes/members"
	"oolio/loyalty-management-service/routes/programs"
	rewardrules "oolio/loyalty-management-service/routes/rewardRules"
	"oolio/loyalty-management-service/workers"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"

	"github.com/oolio-group/pkg/authz/enforcer/opa"
	authzware "github.com/oolio-group/pkg/authz/middlewares"

	"github.com/oolio-group/pkg/eventstreaming"
)

func main() {
	port := os.Getenv("PORT")
	opaService := os.Getenv("OPA_SERVICE_HOST")

	var eb eventstreaming.EventBroker = eventbroker.GetEventBroker()
	if eb != nil {
		_, err := eventbroker.Init()
		if err != nil {
			panic(err)
		}
		err = eb.Subscribe(workers.GetEventSubjectWithPrefix("Loyalty.tasks.birthday.birthday_scan_member.>"), workers.GetEventScriptionGroup("birthday_scan_member"), workers.ScanMemberBirthdayWorker)

		if err != nil {
			slog.Error("Could not subscribe to scan members from org", "error", err)
			panic(err)
		}

		err = eb.Subscribe(workers.GetEventSubjectWithPrefix("Loyalty.tasks.birthday.birthday_unlock.>"), workers.GetEventScriptionGroup("birthday_unlock"), workers.UnlockBirthdayRewardWorker)

		if err != nil {
			slog.Error("Could not subscribe to unlock birthday reward event", "error", err)
			panic(err)
		}

		err = eb.Subscribe(workers.GetEventSubjectWithPrefix("Loyalty.tasks.birthday.birthday_notification.>"), workers.GetEventScriptionGroup("birthday_notification"), workers.SendBirthdayNotificationWorker)

		if err != nil {
			slog.Error("Could not subscribe to birthday_notification event", "error", err)
			panic(err)
		}

		err = eb.Subscribe(workers.GetEventSubjectWithPrefix("Loyalty.orders.>"), workers.GetEventScriptionGroup("datalake_uploader"), workers.DataLakeWorker)
		if err != nil {
			slog.Error("Could not subscribe to order_processor event", "error", err)
			panic(err)
		}
		err = eb.Subscribe(workers.GetEventSubjectWithPrefix("Loyalty.export.>"), workers.GetEventScriptionGroup("customer_export"), workers.CustomerExportWorker)
		if err != nil {
			slog.Error("Could not subscribe to export customers event", "error", err)
			panic(err)
		}

		err = eb.Subscribe(workers.GetEventSubjectWithPrefix("Loyalty.rewards.>"), workers.GetEventScriptionGroup("reward_revision_uploader"), workers.RewardRevisionUploader)
		if err != nil {
			slog.Error("Could not subscribe to reward_processor event", "error", err)
			panic(err)
		}
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Heartbeat("/health"))
	r.Use(middleware.Recoverer)
	r.Use(middleware.StripSlashes)
	r.Use(middlewares.ActivitiesCtx)

	enforcer := opa.NewEngine(opaService, nil)
	r.Use(authzware.NewHTTP(
		enforcer,
		authzware.WithLogger(slog.Default()),
		authzware.WithResponse(func(code int, w http.ResponseWriter, r *http.Request) {
			switch code {
			case http.StatusForbidden:
				render.Render(w, r, models.ErrorMessageResponse{
					StatusCode: http.StatusForbidden,
					Status:     http.StatusText(http.StatusForbidden),
					Message:    "Insufficient permissions"})
			case http.StatusInternalServerError:
				render.Render(w, r, models.ErrorMessageResponse{
					StatusCode: http.StatusInternalServerError,
					Status:     http.StatusText(http.StatusInternalServerError),
					Message:    "Something went wrong"})
			}
		}),
	))

	if err := analytics.InitPostHog(); err != nil {
		slog.Error("Failed to initialize PostHog: ", "error", err)
	}
	defer analytics.Close()

	svc := members.NewService(bepoz.NewProvider(), oolio.OolioProvider{})

	r.Get("/metrics", handlers.Metrics)
	// Note: split different routes into separate files for route management
	r.Route("/organization/{orgId}/members", svc.Routes)
	r.Route("/organization/{orgId}/program", programs.Routes)
	r.Route("/organization/{orgId}/earning-rule", earningrules.Routes)
	r.Route("/organization/{orgId}/members/groups", groups.Routes)
	r.Route("/organization/{orgId}/reward-rule", rewardrules.Routes)
	r.Route("/events/members", events.Routes)
	r.Route("/apple-wallet/organization/{orgId}/members/{memberId}/v1", applewallets.Routes)
	r.Route("/google-wallet/organization/{orgId}", googlewallets.Routes)
	r.Route("/otp", authotp.Routes)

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
		if eb != nil {
			eb.Shutdown()
		}
	}()

	fmt.Println("⚡ listening on: ", port)

	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
