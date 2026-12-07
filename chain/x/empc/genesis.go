package empc

import (
	"errors"
	"math/big"
)

var (
	ErrGenesisSupplyMismatch = errors.New("genesis allocation total does not match declared supply")
	ErrInvalidGenesisAddress = errors.New("genesis allocation contains an empty address")
)

// GenesisAllocation describes an initial balance in indivisible uempc units.
// Amount strings are integers to avoid floating-point rounding.
type GenesisAllocation struct {
	Address string
	Amount  string
}

// ValidateGenesis checks that allocations are non-negative, sum exactly to
// declaredSupplyBase, and do not exceed the fixed EMPC maximum.
// It does not choose or authorize any allocation.
func ValidateGenesis(allocations []GenesisAllocation, declaredSupplyBase string) error {
	declared, ok := new(big.Int).SetString(declaredSupplyBase, 10)
	if !ok || declared.Sign() < 0 {
		return ErrInvalidAmount
	}
	if err := CheckSupply(declared); err != nil {
		return err
	}

	total := new(big.Int)
	for _, allocation := range allocations {
		if allocation.Address == "" {
			return ErrInvalidGenesisAddress
		}
		amount, ok := new(big.Int).SetString(allocation.Amount, 10)
		if !ok || amount.Sign() < 0 {
			return ErrInvalidAmount
		}
		total.Add(total, amount)
		if err := CheckSupply(total); err != nil {
			return err
		}
	}
	if total.Cmp(declared) != 0 {
		return ErrGenesisSupplyMismatch
	}
	return nil
}
