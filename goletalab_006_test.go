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
