package physics

import (
	"testing"

	"wroooom/geom"
)

func TestStepAcceleratesForward(t *testing.T) {
	model := NewModel()
	state := NewState(geom.Vec2{}, 0)
	next := model.Step(state, Controls{Throttle: 1}, 1.0/60.0)
	if next.Velocity.Length() <= state.Velocity.Length() {
		t.Fatalf("expected speed to increase")
	}
}

func TestStepBrakesMotion(t *testing.T) {
	model := NewModel()
	state := NewState(geom.Vec2{}, 0)
	state.Velocity = geom.Vec2{X: 45}
	next := model.Step(state, Controls{Brake: 1}, 1.0/60.0)
	if next.Velocity.Length() >= state.Velocity.Length() {
		t.Fatalf("expected brake to reduce speed")
	}
}

func TestStepSteersHeading(t *testing.T) {
	model := NewModel()
	state := NewState(geom.Vec2{}, 0)
	state.Velocity = geom.Vec2{X: 60}
	next := model.Step(state, Controls{Throttle: 1, Steer: 1}, 1.0/60.0)
	if next.Heading <= state.Heading {
		t.Fatalf("expected heading to increase when steering right")
	}
}

func TestAutoShiftUpAndDown(t *testing.T) {
	model := NewModel()
	state := NewState(geom.Vec2{}, 0)
	state.Gear = 2
	state.Velocity = geom.Vec2{X: 72}
	next := model.Step(state, Controls{Throttle: 1}, 1.0/60.0)
	if next.Gear <= state.Gear {
		t.Fatalf("expected gear to shift up")
	}
	state = next
	state.Gear = 4
	state.Velocity = geom.Vec2{X: 8}
	state.ShiftTimer = 0
	next = model.Step(state, Controls{}, 1.0/60.0)
	if next.Gear >= state.Gear {
		t.Fatalf("expected gear to shift down")
	}
}
