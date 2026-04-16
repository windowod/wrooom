package physics

import (
	"testing"

	"wroooom/geom"
)

func TestArcadeSteeringHasDirectYawAssist(t *testing.T) {
	model := NewModel()
	base := NewState(geom.Vec2{}, 0)
	slow := base
	slow.Velocity = geom.Vec2{X: 3}
	turn := model.Step(slow, Controls{Steer: 1}, 1.0/60.0)
	if turn.Heading <= slow.Heading {
		t.Fatalf("expected heading to increase even at low speed")
	}

	fast := base
	fast.Velocity = geom.Vec2{X: 90}
	fastTurn := model.Step(fast, Controls{Steer: 1}, 1.0/60.0)
	if fastTurn.Heading <= fast.Heading {
		t.Fatalf("expected heading to increase at speed")
	}
}
