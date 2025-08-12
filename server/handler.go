package server

import (
	"fmt"
	"math/big"
	"net/http"

	"1inch.io/andy-go-se-task/core"

	"github.com/ethereum/go-ethereum/common"
)

func GetEstimateHandlerFromRpc(rpcURL string) func(w http.ResponseWriter, r *http.Request) {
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

		gethClient, err := core.NewGETHClient(rpcURL)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to create Geth client: %v", err), http.StatusInternalServerError)
			return
		}
		defer gethClient.Close()

		poolClient := &core.PoolClient{
			ETH:     gethClient,
			Address: poolAddress,
		}

		amountOut, err := poolClient.GetSwapQuote(srcAddress, srcAmount)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to get quote: %v", err), http.StatusInternalServerError)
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
