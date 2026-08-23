package humanize

import (
	"math/big"
	"testing"
)

func TestGoletaHumanize006(t *testing.T) {
	n := big.NewInt(1234567)
	_ = BigComma(n)
	if n.String() != "1234567" {
		t.Fatalf("input=%s", n)
	}
}

func TestGoletaHumanize006Boundary(t *testing.T) {
	n := big.NewInt(1000)
	if got := BigComma(n); got != "1,000" || n.String() != "1000" {
		t.Fatalf("got=%q input=%s", got, n)
	}
}
