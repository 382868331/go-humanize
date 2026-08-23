package humanize

import (
	"testing"
)

func TestGoletaHumanize019(t *testing.T) {
	if got := FormatInteger("", 1234); got != "1,234.00" {
		t.Fatalf("got=%q", got)
	}
}
