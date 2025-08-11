package main

import (
	"fmt"
	"log"
	"net/http"

	"1inch.io/andy-go-se-task/config"
	"1inch.io/andy-go-se-task/server"
)

func main() {
	port := config.GetPort()
	rpcURL := config.RequireRpcURL()
	http.HandleFunc("/estimate", server.GetEstimateHandlerFromRpc(rpcURL))

	fmt.Printf("Server starting on port %s...\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
