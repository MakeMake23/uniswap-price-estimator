package server

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MakeMake23/uniswap-price-estimator/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
)

func TestParseEstimateParams_Success(t *testing.T) {
	req := httptest.NewRequest("GET", "/estimate?pool=0x123&src=0x456&src_amount=100", nil)
	poolAddr, srcAddr, srcAmount, err := parseEstimateParams(req)
	assert.NoError(t, err)
	assert.Equal(t, "0x123", poolAddr)
	assert.Equal(t, "0x456", srcAddr)
	assert.Equal(t, "100", srcAmount)
}

func TestParseEstimateParams_MissingParams(t *testing.T) {
	req := httptest.NewRequest("GET", "/estimate?src=0x456&src_amount=100", nil)
	_, _, _, err := parseEstimateParams(req)
	assert.EqualError(t, err, "missing required query parameters: pool, src, src_amount")
}

func TestGetEstimateHandler_Success(t *testing.T) {
	poolAddress := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")
	token0Address := common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")
	mockClient := new(testutil.MockETHClient)
	handler := GetEstimateHandler(mockClient)

	// Mock dependencies for GetSwapQuote
	token0SlotValue := common.LeftPadBytes(token0Address.Bytes(), 32)
	mockClient.On("GetStorageSlot", poolAddress, uint64(6)).Return(token0SlotValue, nil)

	reservesSlotValue := common.Hex2Bytes("00000000000000000000002b5e3af16b18800000000000000000342770c1b426")
	mockClient.On("GetStorageSlot", poolAddress, uint64(8)).Return(reservesSlotValue, nil)

	req := httptest.NewRequest("GET", "/estimate?pool=0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640&src=0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48&src_amount=1000000", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	expectedBody := "212235106"
	assert.Equal(t, expectedBody, rr.Body.String())
	mockClient.AssertExpectations(t)
}

func TestGetEstimateHandler_BadRequest_InvalidParams(t *testing.T) {
	mockClient := new(testutil.MockETHClient) // No calls expected
	handler := GetEstimateHandler(mockClient)

	req := httptest.NewRequest("GET", "/estimate?pool=0x123", nil) // Missing params
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, rr.Body.String(), "missing required query parameters: pool, src, src_amount\n")
}

func TestGetEstimateHandler_InternalServerError_GetSwapQuoteFails(t *testing.T) {
	poolAddress := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")
	mockClient := new(testutil.MockETHClient)
	handler := GetEstimateHandler(mockClient)
	expectedError := errors.New("RPC error")

	// Mock GetToken0Address to fail
	mockClient.On("GetStorageSlot", poolAddress, uint64(6)).Return(nil, expectedError)

	req := httptest.NewRequest("GET", "/estimate?pool=0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640&src=0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48&src_amount=1000000", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	body, _ := io.ReadAll(rr.Body)
	assert.Contains(t, string(body), expectedError.Error())
	mockClient.AssertExpectations(t)
}

func TestGetEstimateHandler_BadRequest_InvalidAmount(t *testing.T) {
	mockClient := new(testutil.MockETHClient)
	handler := GetEstimateHandler(mockClient)

	req := httptest.NewRequest("GET", "/estimate?pool=0x123&src=0x456&src_amount=not-a-number", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	body, _ := io.ReadAll(rr.Body)
	assert.Contains(t, string(body), "Invalid src_amount")
}
