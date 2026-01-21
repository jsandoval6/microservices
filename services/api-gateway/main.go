package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ride-sharing/shared/env"
)

var (
	httpAddr = env.GetString("HTTP_ADDR", ":8081")
)

func main() {
	log.Println("Starting API Gateway")

	mux := http.NewServeMux()

	mux.HandleFunc("POST /trip/preview", enableCors(handleTripPreview))
	mux.HandleFunc("/ws/drivers", handleDriverWebSocket)
	mux.HandleFunc("/ws/riders", handleRiderWebSocket)

	server := &http.Server{
		Addr:    httpAddr,
		Handler: mux,
	}

	serverError := make(chan error, 1)

	go func() {
		log.Printf("API Gateway listening on %s\n", httpAddr)
		serverError <- server.ListenAndServe()
	}()

	// if err := server.ListenAndServe(); err != nil {
	// 	log.Printf("Http server error: %v \n", err)
	// }

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverError:
		log.Fatalf("could not start server: %v", err)
		
	case sig := <-shutdown:
		log.Printf("starting shutdown: %v", sig)	
		ctx, cancel := context.WithTimeout(context.Background(),10 *  time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("graceful shutdown did not complete in time: %v", err)
			server.Close()
		}
	}
}
