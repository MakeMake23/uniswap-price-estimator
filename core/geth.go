package core

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// GetStorageSlot gets the value of a storage slot at a given position.
func GetStorageSlot(rpcURL string, contractAddress common.Address, slotIndex uint64) ([]byte, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum node: %v", err)
	}
	defer client.Close()

	slotKey := common.BigToHash(new(big.Int).SetUint64(slotIndex))
	var lastBlock *big.Int = nil
	value, err := client.StorageAt(context.Background(), contractAddress, slotKey, lastBlock)
	if err != nil {
		return nil, fmt.Errorf("failed to get storage slot: %v", err)
	}

	return value, nil
}
