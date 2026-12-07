package empc

import (
	"errors"
	"math/big"
	"testing"
)

func TestParseAndFormat(t *testing.T) {
	tests := []struct {
		display string
		base    string
	}{
		{"1", "1000000000"},
		{"0.1", "100000000"},
		{"12.345678901", "12345678901"},
		{"100000000", MaxSupplyBase},
	}
	for _, tt := range tests {
		got, err := Parse(tt.display)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.display, err)
		}
		if got.String() != tt.base {
			t.Fatalf("Parse(%q) = %s, want %s", tt.display, got, tt.base)
		}
		formatted, err := Format(got)
		if err != nil {
			t.Fatalf("Format(%s): %v", got, err)
		}
		parsedAgain, err := Parse(formatted)
		if err != nil || parsedAgain.Cmp(got) != 0 {
			t.Fatalf("round trip failed for %q: %q (%v)", tt.display, formatted, err)
		}
	}
}

func TestParseRejectsInvalidAmounts(t *testing.T) {
	for _, amount := range []string{"", "-1", "+1", ".5", "1.", "1.1234567890", "1e3", "1,000", "abc"} {
		if _, err := Parse(amount); !errors.Is(err, ErrInvalidAmount) {
			t.Errorf("Parse(%q) error = %v, want ErrInvalidAmount", amount, err)
		}
	}
}

func TestFixedSupplyCap(t *testing.T) {
	cap := MaxSupply()
	if cap.String() != MaxSupplyBase {
		t.Fatalf("unexpected cap: %s", cap)
	}
	if err := CheckSupply(cap); err != nil {
		t.Fatalf("cap should be accepted: %v", err)
	}
	over := new(big.Int).Add(cap, big.NewInt(1))
	if !errors.Is(CheckSupply(over), ErrSupplyExceeded) {
		t.Fatal("supply above cap must be rejected")
	}
	if err := CheckSupply(big.NewInt(-1)); !errors.Is(err, ErrInvalidAmount) {
		t.Fatal("negative supply must be rejected")
	}
	// A caller must not be able to mutate the package's cap through MaxSupply.
	cap.SetInt64(0)
	if MaxSupply().String() != MaxSupplyBase {
		t.Fatal("MaxSupply returned a mutable shared value")
	}
}
