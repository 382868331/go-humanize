package humanize

import (
	"testing"
)

func TestGoletaHumanize002(t *testing.T) {
	if got := Comma(-1000); got != "-1,000" {
		t.Fatalf("got=%q", got)
	}
}
