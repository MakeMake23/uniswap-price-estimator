package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

// Get storage slot value at given position
func getStorageSlot(rpcUrl string, contractAddress common.Address, slotIndex uint64) ([]byte, error) {
	client, err := ethclient.Dial(rpcUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum node: %v", err)
	}
	defer client.Close()

	key := common.BigToHash(new(big.Int).SetUint64(slotIndex))
	res, err := client.StorageAt(context.Background(), contractAddress, key, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get storage at slot %d: %v", slotIndex, err)
	}

	return res, nil
}

// Decode reserves from storage data
func decodeReserves(reservesData []byte) (*big.Int, *big.Int) {
	reserve0 := new(big.Int).SetBytes(reservesData[18:32])
	reserve1 := new(big.Int).SetBytes(reservesData[4:18])

	return reserve0, reserve1
}

// Calculate output amount using Uniswap V2 formula
func calculateOutputAmount(
	inputAmount *big.Int,
	reserveIn *big.Int,
	reserveOut *big.Int,
) *big.Int {
	fee := big.NewInt(997)
	denominator := big.NewInt(1000)

	// amountInWithFee = inputAmount * 997
	amountInWithFee := new(big.Int).Mul(inputAmount, fee)

	// numerator = amountInWithFee * reserveOut
	numerator := new(big.Int).Mul(amountInWithFee, reserveOut)

	// denominator = (reserveIn * 1000) + amountInWithFee
	denominator.Mul(reserveIn, denominator)
	denominator.Add(denominator, amountInWithFee)

	// amountOut = numerator / denominator
	amountOut := new(big.Int).Div(numerator, denominator)

	return amountOut
}

func requireRpcUrl() string {
	err := godotenv.Load()
	if err != nil {
		panic(fmt.Errorf("failed to load .env file: %v", err))
	}

	rpcUrl := os.Getenv("RPC_URL")
	if rpcUrl == "" {
		panic("RPC_URL not found in .env file")
	}

	return rpcUrl
}

func main() {
	rpcUrl := requireRpcUrl()

	wethUsdtPoolAddress := common.HexToAddress("0x0d4a11d5eeaac28ec3f61d100daf4d40471f1852")
	usdtAddress := common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7")
	inputTokenAddress := usdtAddress
	const USDT int64 = 1e6
	inputAmount := big.NewInt(10 * USDT)

	token0Slot, err := getStorageSlot(rpcUrl, wethUsdtPoolAddress, 6)
	if err != nil {
		panic(err)
	}
	token0Address := common.BytesToAddress(token0Slot)
	fmt.Printf("Token 0 Address: %s\n", token0Address.String())

	reservesSlot, err := getStorageSlot(rpcUrl, wethUsdtPoolAddress, 8)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Reserves Slot: %s\n", hex.EncodeToString(reservesSlot))

	reserve0, reserve1 := decodeReserves(reservesSlot)
	fmt.Printf("Reserve 0: %s\n", reserve0.String())
	fmt.Printf("Reserve 1: %s\n", reserve1.String())

	var reserveIn, reserveOut *big.Int
	if strings.EqualFold(inputTokenAddress.Hex(), token0Address.Hex()) {
		reserveIn = reserve0
		reserveOut = reserve1
	} else {
		reserveIn = reserve1
		reserveOut = reserve0
	}

	amountOut := calculateOutputAmount(inputAmount, reserveIn, reserveOut)

	fmt.Printf("Input amount: %s\n", inputAmount.String())
	fmt.Printf("Reserve In: %s\n", reserveIn.String())
	fmt.Printf("Reserve Out: %s\n", reserveOut.String())
	fmt.Printf("Output amount: %s\n", amountOut.String())
}
