package humanize

import (
	"testing"
	"time"
)

func TestGoletaHumanize018(t *testing.T) {
	b := time.Unix(0, 0)
	if got := RelTime(b, b.Add(time.Minute), "earlier", "later"); got != "1 minute earlier" {
		t.Fatalf("got=%q", got)
	}
}
