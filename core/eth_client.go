package core

import (
	"github.com/ethereum/go-ethereum/common"
)

type ETHClient interface {
	GetStorageSlot(contractAddress common.Address, slotIndex uint64) ([]byte, error)
	Close()
}
