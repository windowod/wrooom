package physics

import (
	"testing"

	"wroooom/geom"
)

func TestStepRemovesSidewaysVelocity(t *testing.T) {
	model := NewModel()
	state := NewState(geom.Vec2{}, 0)
	state.Velocity = geom.Vec2{X: 40, Y: 25}
	next := model.Step(state, Controls{}, 1.0/60.0)
	if next.Velocity.Y != 0 {
		t.Fatalf("expected sideways velocity to be removed, got %v", next.Velocity.Y)
	}
}
