package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/MakeMake23/uniswap-price-estimator/config"
	"github.com/MakeMake23/uniswap-price-estimator/server"
)

func main() {
	srv, cleanup, err := setupServer()
	if err != nil {
		log.Fatalf("Failed to setup server: %v", err)
	}
	defer cleanup()

	log.Printf("Server starting on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupServer() (serv *http.Server, cleanup func(), err error) {
	port := config.GetPort()
	rpcURL, err := config.GetRpcURL()
	if err != nil {
		return nil, nil, err
	}

	getEstimateHandler, cleanup, err := server.GetEstimateHandlerFromRpc(rpcURL)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create handler: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/estimate", getEstimateHandler)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: mux,
	}

	return srv, cleanup, nil
}
