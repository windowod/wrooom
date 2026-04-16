package track

import (
	"math"
	"testing"

	"wroooom/consts"
	"wroooom/geom"
)

func TestTrackBuildsClosedLoop(t *testing.T) {
	tr := New(consts.DefaultTrackControlPoints, consts.TrackWidth)
	if got := len(tr.Centerline); got <= len(consts.DefaultTrackControlPoints) {
		t.Fatalf("centerline len = %d, want smoothed track longer than base control points", got)
	}
	if tr.Length() < 6000 || tr.Length() > 9000 {
		t.Fatalf("track length = %.2f, want realistic lap length", tr.Length())
	}
	if len(tr.LeftBoundary) != len(tr.Centerline) || len(tr.RightBoundary) != len(tr.Centerline) {
		t.Fatalf("boundary lengths do not match centerline")
	}
	if math.IsNaN(tr.StartHeading) || math.IsInf(tr.StartHeading, 0) {
		t.Fatalf("start heading not initialized")
	}
	if len(tr.TurnDirection) != len(tr.Centerline) {
		t.Fatalf("turn direction length mismatch")
	}
	maxCorner := 0.0
	for i := 0; i < len(tr.Centerline); i++ {
		prev := tr.Centerline[(i-1+len(tr.Centerline))%len(tr.Centerline)]
		cur := tr.Centerline[i]
		next := tr.Centerline[(i+1)%len(tr.Centerline)]
		in := cur.Sub(prev).Normalize()
		out := next.Sub(cur).Normalize()
		delta := math.Abs(angleDelta(in.Angle(), out.Angle()))
		if delta > maxCorner {
			maxCorner = delta
		}
	}
	if maxCorner > 0.95 {
		t.Fatalf("track has sharp corners: max delta = %.3f rad", maxCorner)
	}
}

func TestTrackContainsCenterlineAndRejectsFarPoint(t *testing.T) {
	tr := New(consts.DefaultTrackControlPoints, consts.TrackWidth)
	p := tr.Centerline[2]
	if !tr.IsInsideTrack(p, 10) {
		t.Fatalf("expected point on centerline to be inside track")
	}
	far := geom.Vec2{X: p.X + 1000, Y: p.Y + 1000}
	if tr.IsInsideTrack(far, 0) {
		t.Fatalf("expected far point to be outside track")
	}
}

func TestCrossesStartLine(t *testing.T) {
	tr := New(consts.DefaultTrackControlPoints, consts.TrackWidth)
	a, b := tr.StartLine()
	mid := geom.Vec2{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
	prev := mid.Sub(geom.Vec2{X: 0, Y: 40})
	curr := mid.Add(geom.Vec2{X: 0, Y: 40})
	if !tr.CrossesStartLine(prev, curr) {
		t.Fatalf("expected segment to cross start line")
	}
}

func TestNearestPointProgressMonotonicNearSegment(t *testing.T) {
	tr := New(consts.DefaultTrackControlPoints, consts.TrackWidth)
	s := tr.Segments[0]
	p1, _ := projectPoint(s.A.Add(s.B.Sub(s.A).Scale(0.2)), s.A, s.B)
	p2, _ := projectPoint(s.A.Add(s.B.Sub(s.A).Scale(0.8)), s.A, s.B)
	n1 := tr.NearestPoint(p1)
	n2 := tr.NearestPoint(p2)
	if math.Abs(n1.Distance-n2.Distance) > 1e-6 {
		t.Fatalf("expected points on same segment to have same distance to track")
	}
	if !(n2.Along > n1.Along) {
		t.Fatalf("expected along progress to increase along the segment")
	}
}
