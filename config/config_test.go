package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetPort_Default(t *testing.T) {
	originalPort := os.Getenv("PORT")
	os.Unsetenv("PORT")
	defer os.Setenv("PORT", originalPort)

	port := GetPort()
	assert.Equal(t, "8080", port)
}

func TestGetPort_FromEnv(t *testing.T) {
	originalPort := os.Getenv("PORT")
	os.Setenv("PORT", "9999")
	defer os.Setenv("PORT", originalPort)

	port := GetPort()
	assert.Equal(t, "9999", port)
}

func TestGetRpcURL_Success(t *testing.T) {
	originalRpcURL := os.Getenv("RPC_URL")
	os.Setenv("RPC_URL", "http://localhost:8545")
	defer os.Setenv("RPC_URL", originalRpcURL)

	rpcURL, err := GetRpcURL()
	assert.NoError(t, err)
	assert.Equal(t, "http://localhost:8545", rpcURL)
}

func TestGetRpcURL_Error(t *testing.T) {
	originalRpcURL := os.Getenv("RPC_URL")
	os.Unsetenv("RPC_URL")
	defer os.Setenv("RPC_URL", originalRpcURL)

	rpcURL, err := GetRpcURL()
	assert.Error(t, err)
	assert.Equal(t, "", rpcURL)
	assert.EqualError(t, err, "RPC_URL must be set")
}
