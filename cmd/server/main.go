package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"streetlighting/internal/config"
)

func main() {
	cfg := config.Load()
	app := buildService(cfg)
	server := &http.Server{Addr: cfg.Addr, Handler: app.routes()}
	go app.selfCheck()
	go app.consumeEvents()
	go app.schedule()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	go func() {
		<-sig
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
		_ = app.recorder.Close()
	}()
	log.Printf("streetlighting %s listening on %s", VersionString(), cfg.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
