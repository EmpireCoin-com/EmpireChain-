// Package empc contains the canonical EMPC denomination and amount rules.
// This package is a deterministic token-parameter foundation; it is not yet
// wired into a Cosmos SDK application or a Mainnet genesis.
package empc

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

const (
	// DisplayDenom is the human-readable currency denomination.
	DisplayDenom = "EMPC"
	// BaseDenom is the smallest indivisible EMPC unit.
	BaseDenom = "uempc"
	// DisplayExponent means one EMPC equals 10^9 uempc.
	DisplayExponent = 9
	// MaxSupplyDisplay is the proposed fixed maximum supply in EMPC.
	MaxSupplyDisplay = "100000000"
	// MaxSupplyBase is the same supply expressed in indivisible uempc.
	MaxSupplyBase = "100000000000000000"
)

var (
	ErrInvalidAmount = errors.New("invalid EMPC amount")
	ErrSupplyExceeded = errors.New("EMPC maximum supply exceeded")
	scale = new(big.Int).Exp(big.NewInt(10), big.NewInt(DisplayExponent), nil)
	maxSupply, _ = new(big.Int).SetString(MaxSupplyBase, 10)
)

// Parse converts a non-negative decimal EMPC amount into base units.
// It rejects scientific notation, signs, commas, and more than 9 decimals.
func Parse(amount string) (*big.Int, error) {
	amount = strings.TrimSpace(amount)
	if amount == "" || strings.HasPrefix(amount, "-") || strings.HasPrefix(amount, "+") {
		return nil, ErrInvalidAmount
	}

	parts := strings.Split(amount, ".")
	if len(parts) > 2 || parts[0] == "" {
		return nil, ErrInvalidAmount
	}
	if !digitsOnly(parts[0]) {
		return nil, ErrInvalidAmount
	}

	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
		if fraction == "" || len(fraction) > DisplayExponent || !digitsOnly(fraction) {
			return nil, ErrInvalidAmount
		}
	}
	fraction += strings.Repeat("0", DisplayExponent-len(fraction))

	whole, ok := new(big.Int).SetString(parts[0], 10)
	if !ok {
		return nil, ErrInvalidAmount
	}
	whole.Mul(whole, scale)

	if fraction != "" {
		fractionValue, ok := new(big.Int).SetString(fraction, 10)
		if !ok {
			return nil, ErrInvalidAmount
		}
		whole.Add(whole, fractionValue)
	}
	return whole, nil
}

// Format converts non-negative base units to a canonical decimal EMPC string.
func Format(baseUnits *big.Int) (string, error) {
	if baseUnits == nil || baseUnits.Sign() < 0 {
		return "", ErrInvalidAmount
	}
	whole := new(big.Int)
	remainder := new(big.Int)
	whole.QuoRem(baseUnits, scale, remainder)
	if remainder.Sign() == 0 {
		return whole.String(), nil
	}
	fraction := strings.Repeat("0", DisplayExponent-len(remainder.String())) + remainder.String()
	fraction = strings.TrimRight(fraction, "0")
	return whole.String() + "." + fraction, nil
}

// CheckSupply rejects negative supply or supply above the proposed fixed cap.
func CheckSupply(totalBaseUnits *big.Int) error {
	if totalBaseUnits == nil || totalBaseUnits.Sign() < 0 {
		return ErrInvalidAmount
	}
	if totalBaseUnits.Cmp(maxSupply) > 0 {
		return ErrSupplyExceeded
	}
	return nil
}

// MaxSupply returns a copy so callers cannot mutate the package constant.
func MaxSupply() *big.Int {
	return new(big.Int).Set(maxSupply)
}

func digitsOnly(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
