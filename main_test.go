package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetupServer_Success(t *testing.T) {
	originalPort := os.Getenv("PORT")
	originalRpcURL := os.Getenv("RPC_URL")
	os.Setenv("PORT", "8081")
	os.Setenv("RPC_URL", "https://eth.public-rpc.com")

	restoreOriginalVars := func() {
		os.Setenv("PORT", originalPort)
		os.Setenv("RPC_URL", originalRpcURL)
	}
	defer restoreOriginalVars()

	srv, cleanup, err := setupServer()

	assert.NoError(t, err)
	assert.NotNil(t, srv)
	assert.NotNil(t, cleanup)
	assert.Equal(t, ":8081", srv.Addr)

	assert.NotPanics(t, func() {
		cleanup()
	})
}

func TestSetupServer_MissingRpcURL(t *testing.T) {
	originalRpcURL := os.Getenv("RPC_URL")
	os.Unsetenv("RPC_URL")
	defer os.Setenv("RPC_URL", originalRpcURL)

	_, _, err := setupServer()

	assert.Error(t, err)
	assert.EqualError(t, err, "RPC_URL must be set")
}
