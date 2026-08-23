package humanize

import (
	"math/big"
	"testing"
)

func TestGoletaHumanize016(t *testing.T) {
	if got := BigIBytes(big.NewInt(1000)); got != "1000 B" {
		t.Fatalf("got=%q", got)
	}
}
