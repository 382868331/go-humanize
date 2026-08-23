package humanize

import (
	"testing"
)

func TestGoletaHumanize014(t *testing.T) {
	if got := CommafWithDigits(1234.567, 2); got != "1,234.56" {
		t.Fatalf("got=%q", got)
	}
}
