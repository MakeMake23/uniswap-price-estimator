package core

import (
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

type PoolClient struct {
	ETH     ETHClient
	Address common.Address
}

// GetSwapQuote calculates the expected output amount for a swap in a given pool.
func (p *PoolClient) GetSwapQuote(inputTokenAddress common.Address, inputAmount *big.Int) (*big.Int, error) {
	token0Address, err := p.GetToken0Address()
	if err != nil {
		return nil, err
	}
	reserveIn, reserveOut, err := p.GetReserves()
	if err != nil {
		return nil, err
	}
	isNotToken0 := !strings.EqualFold(inputTokenAddress.Hex(), token0Address.Hex())
	if isNotToken0 {
		reserveIn, reserveOut = reserveOut, reserveIn
	}
	amountOut := GetAmountOut(inputAmount, reserveIn, reserveOut)
	return amountOut, nil
}

// GetToken0Address retrieves the address of token0 from the pool contract.
func (p *PoolClient) GetToken0Address() (common.Address, error) {
	const token0SlotIndex = 6
	token0Slot, err := p.ETH.GetStorageSlot(p.Address, token0SlotIndex)
	if err != nil {
		return common.Address{}, err
	}
	return common.BytesToAddress(token0Slot), nil
}

// GetReserves retrieves the reserves from the pool contract.
func (p *PoolClient) GetReserves() (reserve0 *big.Int, reserve1 *big.Int, err error) {
	const reservesSlotIndex = 8
	reservesSlot, err := p.ETH.GetStorageSlot(p.Address, reservesSlotIndex)
	if err != nil {
		return nil, nil, err
	}
	reserve0, reserve1 = DecodeReserves(reservesSlot)
	return
}

// DecodeReserves decodes token reserves from a storage slot value.
func DecodeReserves(slotValue []byte) (reserve0 *big.Int, reserve1 *big.Int) {
	last14Bytes := slotValue[18:32]
	next14Bytes := slotValue[4:18]
	reserve0 = new(big.Int).SetBytes(last14Bytes)
	reserve1 = new(big.Int).SetBytes(next14Bytes)
	return
}

// GetAmountOut calculates the output amount for a given input amount and reserves.
func GetAmountOut(inputAmount, reserveIn, reserveOut *big.Int) *big.Int {
	feeNumerator := int64(3)
	feeBasis := int64(1000)

	afterFeeNumerator := big.NewInt(feeBasis - feeNumerator)
	amountInAfterFeeNumerator := new(big.Int).Mul(inputAmount, afterFeeNumerator)

	resultNumerator := new(big.Int).Mul(amountInAfterFeeNumerator, reserveOut)

	resultDenominator := new(big.Int).Mul(reserveIn, big.NewInt(feeBasis))
	resultDenominator.Add(resultDenominator, amountInAfterFeeNumerator)

	return new(big.Int).Div(resultNumerator, resultDenominator)
}
