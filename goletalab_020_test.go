package humanize

import (
	"testing"
)

func TestGoletaHumanize020(t *testing.T) {
	if got := FtoaWithDigits(1.234, 2); got != "1.23" {
		t.Fatalf("got=%q", got)
	}
}
