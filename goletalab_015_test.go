package humanize

import (
	"math/big"
	"testing"
)

func TestGoletaHumanize015(t *testing.T) {
	if got := BigBytes(big.NewInt(1000)); got != "1.0 kB" {
		t.Fatalf("got=%q", got)
	}
}
