package empc

import (
	"errors"
	"testing"
)

func TestValidateGenesis(t *testing.T) {
	allocations := []GenesisAllocation{
		{Address: "empc1ownerplaceholder", Amount: "70000000000000000"},
		{Address: "empc1communityplaceholder", Amount: "30000000000000000"},
	}
	if err := ValidateGenesis(allocations, MaxSupplyBase); err != nil {
		t.Fatalf("valid allocation rejected: %v", err)
	}
}

func TestValidateGenesisRejectsMismatch(t *testing.T) {
	allocations := []GenesisAllocation{{Address: "empc1placeholder", Amount: "10"}}
	if !errors.Is(ValidateGenesis(allocations, "11"), ErrGenesisSupplyMismatch) {
		t.Fatal("expected declared supply mismatch")
	}
}

func TestValidateGenesisRejectsOverCap(t *testing.T) {
	overCap := "100000000000000001"
	allocations := []GenesisAllocation{{Address: "empc1placeholder", Amount: overCap}}
	if !errors.Is(ValidateGenesis(allocations, overCap), ErrSupplyExceeded) {
		t.Fatal("expected over-cap supply rejection")
	}
}

func TestValidateGenesisRejectsInvalidEntries(t *testing.T) {
	cases := []struct {
		name string
		rows []GenesisAllocation
		want error
	}{
		{"empty address", []GenesisAllocation{{Address: "", Amount: "1"}}, ErrInvalidGenesisAddress},
		{"negative amount", []GenesisAllocation{{Address: "empc1placeholder", Amount: "-1"}}, ErrInvalidAmount},
		{"fractional base unit", []GenesisAllocation{{Address: "empc1placeholder", Amount: "1.5"}}, ErrInvalidAmount},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !errors.Is(ValidateGenesis(tc.rows, "1"), tc.want) {
				t.Fatalf("expected %v", tc.want)
			}
		})
	}
}
