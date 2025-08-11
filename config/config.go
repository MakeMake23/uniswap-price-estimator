package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func RequirerpcURL() string {
	err := godotenv.Load()
	if err != nil {
		panic(fmt.Errorf("failed to load .env file: %v", err))
	}

	rpcURL := os.Getenv("RPC_URL")
	if rpcURL == "" {
		panic("RPC_URL not found in .env file")
	}

	return rpcURL
}
