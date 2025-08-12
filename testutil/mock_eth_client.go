package testutil

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/mock"
)

// MockETHClient is a mock implementation of the ETHClient interface.
type MockETHClient struct {
	mock.Mock
}

// GetStorageSlot mocks the GetStorageSlot method.
func (m *MockETHClient) GetStorageSlot(contractAddress common.Address, slotIndex uint64) ([]byte, error) {
	result := m.Called(contractAddress, slotIndex)
	if result.Get(0) == nil {
		return nil, result.Error(1)
	}
	return result.Get(0).([]byte), result.Error(1)
}

// Close mocks the Close method.
func (m *MockETHClient) Close() {
	m.Called()
}
