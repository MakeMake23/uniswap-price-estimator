package core

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// GETHClient is an implementation of ETHClient using go-ethereum.
type GETHClient struct {
	client *ethclient.Client
}

// NewGETHClient creates a new GethClient.
func NewGETHClient(rpcURL string) (*GETHClient, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum node: %v", err)
	}
	return &GETHClient{client: client}, nil
}

// GetStorageSlot gets the value of a storage slot at a given position.
func (g *GETHClient) GetStorageSlot(contractAddress common.Address, slotIndex uint64) ([]byte, error) {
	slotKey := common.BigToHash(new(big.Int).SetUint64(slotIndex))
	var lastBlock *big.Int = nil
	value, err := g.client.StorageAt(context.Background(), contractAddress, slotKey, lastBlock)
	if err != nil {
		return nil, fmt.Errorf("failed to get storage slot: %v", err)
	}

	return value, nil
}

// Close closes the Geth client.
func (g *GETHClient) Close() {
	g.client.Close()
}
