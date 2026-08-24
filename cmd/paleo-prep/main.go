package main

import (
	"example.com/paleo-prep-campaign/internal/api"
	"example.com/paleo-prep-campaign/internal/app"
	"example.com/paleo-prep-campaign/internal/clock"
	"example.com/paleo-prep-campaign/internal/config"
	"example.com/paleo-prep-campaign/internal/ids"
	"example.com/paleo-prep-campaign/internal/metrics"
	"example.com/paleo-prep-campaign/internal/notify"
	"example.com/paleo-prep-campaign/internal/store"
	"log"
	"net/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	service := app.New(store.New(), ids.NewGenerator(), clock.System{}, notify.NewDispatcher(), metrics.New())
	server := api.New(service)
	log.Printf("paleo preparation service listening on %s", cfg.Address)
	log.Fatal(http.ListenAndServe(cfg.Address, server.Handler()))
}
