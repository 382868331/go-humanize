package humanize

import (
	"testing"
)

func TestGoletaHumanize005(t *testing.T) {
	if got := FormatFloat("+0.00", .5); got != "+0.50" {
		t.Fatalf("got=%q", got)
	}
}
