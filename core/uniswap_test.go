package core

import (
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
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

func TestDecodeReserves(t *testing.T) {
	last14Bytes := "8f9a4b2dce37a6e0d45b13f82ca9"
	middle14Bytes := "b41f6e8d7c2a59d0ef1348a9cb72"
	first4Bytes := "3fa7b1c2"

	slotValue := common.FromHex(first4Bytes + middle14Bytes + last14Bytes)

	expectedReserve0, _ := new(big.Int).SetString("2912608977100618153392023583337641", 10)
	expectedReserve1, _ := new(big.Int).SetString("3653324016091218463458640895003506", 10)

	reserve0, reserve1 := DecodeReserves(slotValue)

	assert.Equal(t, 0, expectedReserve0.Cmp(reserve0), "Reserve0 should match expected value")
	assert.Equal(t, 0, expectedReserve1.Cmp(reserve1), "Reserve1 should match expected value")
}

func TestGetAmountOut(t *testing.T) {
	inputAmount := big.NewInt(1000)
	reserveIn := big.NewInt(100000)
	reserveOut := big.NewInt(200000)

	expectedAmountOut := big.NewInt(1974)

	amountOut := GetAmountOut(inputAmount, reserveIn, reserveOut)

	assert.Equal(t, 0, expectedAmountOut.Cmp(amountOut), "Amount out should be calculated correctly")
}

func TestPoolClient_GetToken0Address(t *testing.T) {
	mockClient := new(MockETHClient)
	poolAddress := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")
	expectedToken0 := common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")

	slotValue := common.LeftPadBytes(expectedToken0.Bytes(), 32)
	token0SlotIdx := uint64(6)

	mockClient.On("GetStorageSlot", poolAddress, token0SlotIdx).Return(slotValue, nil)

	poolClient := &PoolClient{
		ETH:     mockClient,
		Address: poolAddress,
	}

	token0, err := poolClient.GetToken0Address()

	assert.NoError(t, err)
	assert.Equal(t, expectedToken0, token0)
	mockClient.AssertExpectations(t)
}

func TestPoolClient_GetReserves(t *testing.T) {
	mockClient := new(MockETHClient)
	poolAddress := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")

	slotValue := common.Hex2Bytes("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	reservesSlotIdx := uint64(8)

	mockClient.On("GetStorageSlot", poolAddress, reservesSlotIdx).Return(slotValue, nil)

	poolClient := &PoolClient{
		ETH:     mockClient,
		Address: poolAddress,
	}

	_, _, err := poolClient.GetReserves()

	assert.NoError(t, err)
	mockClient.AssertExpectations(t)
}

func TestPoolClient_GetSwapQuote(t *testing.T) {
	mockClient := new(MockETHClient)
	poolAddress := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")
	token0Address := common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")

	// Mock GetToken0Address call
	token0SlotValue := common.LeftPadBytes(token0Address.Bytes(), 32)
	mockClient.On("GetStorageSlot", poolAddress, uint64(6)).Return(token0SlotValue, nil)

	// Mock GetReserves call
	reservesSlotValue := common.Hex2Bytes("00000000000000000000002b5e3af16b18800000000000000000342770c1b426")
	mockClient.On("GetStorageSlot", poolAddress, uint64(8)).Return(reservesSlotValue, nil)

	poolClient := &PoolClient{
		ETH:     mockClient,
		Address: poolAddress,
	}

	var USDC int64 = 1e6
	inputAmount := big.NewInt(1 * USDC)
	_, err := poolClient.GetSwapQuote(token0Address, inputAmount)

	assert.NoError(t, err)
	mockClient.AssertExpectations(t)
}

func TestPoolClient_GetSwapQuote_WithToken1(t *testing.T) {
	mockClient := new(MockETHClient)
	poolAddress := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")
	token0Address := common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")
	token1Address := common.HexToAddress("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")

	// Mock GetToken0Address call
	token0SlotValue := common.LeftPadBytes(token0Address.Bytes(), 32)
	mockClient.On("GetStorageSlot", poolAddress, uint64(6)).Return(token0SlotValue, nil)

	// Mock GetReserves call
	reservesSlotValue := common.Hex2Bytes("00000000000000000000002b5e3af16b18800000000000000000342770c1b426")
	mockClient.On("GetStorageSlot", poolAddress, uint64(8)).Return(reservesSlotValue, nil)

	poolClient := &PoolClient{
		ETH:     mockClient,
		Address: poolAddress,
	}

	inputAmount := new(big.Int)
	inputAmount.SetString("1000000000000000000", 10)

	_, err := poolClient.GetSwapQuote(token1Address, inputAmount)

	assert.NoError(t, err)
	mockClient.AssertExpectations(t)
}

func TestPoolClient_GetToken0Address_Error(t *testing.T) {
	mockClient := new(MockETHClient)
	poolAddress := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")
	expectedError := errors.New("RPC error")

	mockClient.On("GetStorageSlot", poolAddress, uint64(6)).Return(nil, expectedError)

	poolClient := &PoolClient{
		ETH:     mockClient,
		Address: poolAddress,
	}

	_, err := poolClient.GetToken0Address()

	assert.Error(t, err)
	assert.Equal(t, expectedError, err)
	mockClient.AssertExpectations(t)
}

func TestPoolClient_GetReserves_Error(t *testing.T) {
	mockClient := new(MockETHClient)
	poolAddress := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")
	expectedError := errors.New("RPC error")

	mockClient.On("GetStorageSlot", poolAddress, uint64(8)).Return(nil, expectedError)

	poolClient := &PoolClient{
		ETH:     mockClient,
		Address: poolAddress,
	}

	_, _, err := poolClient.GetReserves()

	assert.Error(t, err)
	assert.Equal(t, expectedError, err)
	mockClient.AssertExpectations(t)
}

func TestPoolClient_GetSwapQuote_GetToken0Address_Error(t *testing.T) {
	mockClient := new(MockETHClient)
	poolAddress := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")
	expectedError := errors.New("RPC error")

	mockClient.On("GetStorageSlot", poolAddress, uint64(6)).Return(nil, expectedError)

	poolClient := &PoolClient{
		ETH:     mockClient,
		Address: poolAddress,
	}

	inputAmount := big.NewInt(1e6)
	_, err := poolClient.GetSwapQuote(common.Address{}, inputAmount)

	assert.Error(t, err)
	assert.Equal(t, expectedError, err)
	mockClient.AssertExpectations(t)
}

func TestPoolClient_GetSwapQuote_GetReserves_Error(t *testing.T) {
	mockClient := new(MockETHClient)
	poolAddress := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")
	token0Address := common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")
	expectedError := errors.New("RPC error")

	// Mock GetToken0Address call to succeed
	token0SlotValue := common.LeftPadBytes(token0Address.Bytes(), 32)
	mockClient.On("GetStorageSlot", poolAddress, uint64(6)).Return(token0SlotValue, nil)

	// Mock GetReserves call to fail
	mockClient.On("GetStorageSlot", poolAddress, uint64(8)).Return(nil, expectedError)

	poolClient := &PoolClient{
		ETH:     mockClient,
		Address: poolAddress,
	}

	inputAmount := big.NewInt(1e6)
	_, err := poolClient.GetSwapQuote(token0Address, inputAmount)

	assert.Error(t, err)
	assert.Equal(t, expectedError, err)
	mockClient.AssertExpectations(t)
}
