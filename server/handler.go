package server

import (
	"fmt"
	"math/big"
	"net/http"

	"github.com/MakeMake23/uniswap-price-estimator/core"

	"github.com/ethereum/go-ethereum/common"
)

// GetEstimateHandlerFromRpc creates an HTTP handler by first connecting to an Ethereum node via RPC.
func GetEstimateHandlerFromRpc(rpcURL string) (handler http.HandlerFunc, cleanup func(), err error) {
	ethClient, err := core.NewGETHClient(rpcURL)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to Ethereum node: %w", err)
	}

	handler = GetEstimateHandler(ethClient)
	cleanup = func() {
		ethClient.Close()
	}

	return handler, cleanup, nil
}

// GetEstimateHandler creates an HTTP handler for the estimate endpoint, using a provided ETHClient.
func GetEstimateHandler(ethClient core.ETHClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		poolAddressStr, srcAddressStr, srcAmountStr, err := parseEstimateParams(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		poolAddress := common.HexToAddress(poolAddressStr)
		srcAddress := common.HexToAddress(srcAddressStr)

		srcAmount, ok := new(big.Int).SetString(srcAmountStr, 10)
		if !ok {
			http.Error(w, "Invalid src_amount", http.StatusBadRequest)
			return
		}

		poolClient := &core.PoolClient{
			ETH:     ethClient,
			Address: poolAddress,
		}

		amountOut, err := poolClient.GetSwapQuote(srcAddress, srcAmount)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, amountOut.String())
	}
}

func parseEstimateParams(r *http.Request) (string, string, string, error) {
	poolAddressStr := r.URL.Query().Get("pool")
	srcAddressStr := r.URL.Query().Get("src")
	srcAmountStr := r.URL.Query().Get("src_amount")

	if poolAddressStr == "" || srcAddressStr == "" || srcAmountStr == "" {
		return "", "", "", fmt.Errorf("missing required query parameters: pool, src, src_amount")
	}

	return poolAddressStr, srcAddressStr, srcAmountStr, nil
}
