package config

import (
	"os"

	"github.com/joho/godotenv"
)

func init() {
	_ = godotenv.Load()
}

func RequireRpcURL() string {
	rpcURL := os.Getenv("RPC_URL")
	if rpcURL == "" {
		panic("RPC_URL not found in environment")
	}
	return rpcURL
}

func GetPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		return "8080"
	}
	return port
}
