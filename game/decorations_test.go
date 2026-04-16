package game

import (
	"math"
	"testing"

	"wroooom/geom"
	"wroooom/track"
)

func TestStraightRuns(t *testing.T) {
	runs := straightRuns([]float64{0.01, 0.02, 0.5, 0.01, 0.01, 0.01, 0.4, 0.02, 0.02, 0.02}, 0.05, 2)
	if len(runs) != 2 {
		t.Fatalf("expected 2 runs, got %d", len(runs))
	}
	if runs[0].Start != 0 || runs[0].End != 1 || runs[0].Count != 2 {
		t.Fatalf("unexpected first run: %+v", runs[0])
	}
	if runs[1].Start != 3 || runs[1].End != 5 || runs[1].Count != 3 {
		t.Fatalf("unexpected second run: %+v", runs[1])
	}
}

func TestPointAtDistance(t *testing.T) {
	tk := &track.Track{
		Segments: []track.Segment{
			{A: geom.Vec2{X: 0, Y: 0}, B: geom.Vec2{X: 10, Y: 0}, Length: 10, Cumulative: 0},
			{A: geom.Vec2{X: 10, Y: 0}, B: geom.Vec2{X: 10, Y: 10}, Length: 10, Cumulative: 10},
		},
		LengthTotal: 20,
	}

	p, tangent := pointAtDistance(tk, 5)
	if math.Abs(p.X-5) > 1e-9 || math.Abs(p.Y) > 1e-9 {
		t.Fatalf("unexpected point for first segment: %+v", p)
	}
	if math.Abs(tangent.X-1) > 1e-9 || math.Abs(tangent.Y) > 1e-9 {
		t.Fatalf("unexpected tangent for first segment: %+v", tangent)
	}

	p, tangent = pointAtDistance(tk, 15)
	if math.Abs(p.X-10) > 1e-9 || math.Abs(p.Y-5) > 1e-9 {
		t.Fatalf("unexpected point for second segment: %+v", p)
	}
	if math.Abs(tangent.X) > 1e-9 || math.Abs(tangent.Y-1) > 1e-9 {
		t.Fatalf("unexpected tangent for second segment: %+v", tangent)
	}
}
