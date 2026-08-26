package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wyw14/cry-155/internal/runtime"
)

func main() {
	cfg := runtime.ConfigFromEnv()
	app := runtime.New(cfg)
	server := &http.Server{Addr: cfg.Address, Handler: app.Handler(), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdown)
	// Stop background monitoring streams (probe -> monitor -> guard) before
	// exiting. Without this, a probe pulse arriving during teardown can send
	// on a closing channel and panic, leaving the rectifier latched at its
	// last setpoint until the process is restarted.
	app.Close()
	data, _ := json.Marshal(app.Health())
	log.Printf("copperrefine stopped: %s", data)
}
