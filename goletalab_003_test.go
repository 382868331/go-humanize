package humanize

import (
	"testing"
	"time"
)

func TestGoletaHumanize003(t *testing.T) {
	base := time.Unix(0, 0)
	got := RelTime(base.Add(3*time.Minute), base, "earlier", "later")
	if got != "3 minutes later" {
		t.Fatalf("got=%q", got)
	}
}

func TestGoletaHumanize003Boundary(t *testing.T) {
	base := time.Unix(0, 0)
	got := RelTime(base.Add(3*time.Hour), base, "earlier", "later")
	if got != "3 hours later" {
		t.Fatalf("got=%q", got)
	}
}
