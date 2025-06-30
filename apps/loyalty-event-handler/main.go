package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"oolio/loyalty-event-handler/handlers"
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

	r.Get("/metrics", handlers.Metrics)
	r.Post("/events/order-paid", handlers.OrderPaidHandler)
	r.Post("/events/order-on-account", handlers.OrderOnAccountHandler)

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: r,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()

		log.Print("SIGTERM received. Gracefully shutting down server")
		if err := httpServer.Shutdown(ctx); err != nil {
			log.Fatal(err)
		}
	}()

	fmt.Println("⚡ listening on: ", port)

	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
