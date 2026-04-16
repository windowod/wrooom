package physics

import "testing"

func TestLowSpeedSteerAssist(t *testing.T) {
	if got := lowSpeedSteerAssist(0); got <= 1 {
		t.Fatalf("expected low speed assist > 1, got %v", got)
	}
	if got := lowSpeedSteerAssist(200); got != 1 {
		t.Fatalf("expected high speed assist to fade to 1, got %v", got)
	}
}
