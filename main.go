package main

import (
	"fmt"
	"math/big"

	"1inch.io/andy-go-se-task/config"
	"1inch.io/andy-go-se-task/core"
	"github.com/ethereum/go-ethereum/common"
)

const USDT = 1e6

func main() {
	rpcURL := config.RequirerpcURL()

	poolClient := &core.PoolClient{
		RpcURL:  rpcURL,
		Address: common.HexToAddress("0x0d4a11d5eeaac28ec3f61d100daf4d40471f1852"),
	}

	// usdtAddress := common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7")
	wethAddress := common.HexToAddress("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	inputAddress := wethAddress
	// _10USDT := big.NewInt(10 * USDT)
	_30ETH, _ := new(big.Int).SetString("30000000000000000000", 10)

	inputAmount := _30ETH

	amountOut, err := poolClient.GetSwapQuote(inputAddress, inputAmount)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Amount out: %s\n", amountOut.String())
}
