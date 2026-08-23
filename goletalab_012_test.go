package humanize

import (
	"testing"
)

func TestGoletaHumanize012(t *testing.T) {
	if got := BytesN(82854982, 3); got != "82.8 MB" {
		t.Fatalf("got=%q", got)
	}
}
