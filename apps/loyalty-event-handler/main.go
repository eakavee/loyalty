package main

import (
	"fmt"
	"net/http"
	"oolio/loyalty-event-handler/handlers"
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

	r.Get("/metrics", handlers.Metrics)
	r.Post("/events/order-paid", handlers.OrderPaidHandler)

	fmt.Println("⚡ listening on: ", port)

	err := http.ListenAndServe(fmt.Sprintf(":%s", port), r)
	if err != nil {
		panic(err)
	}
}
