package race

import (
	"testing"

	"wroooom/consts"
	"wroooom/geom"
	"wroooom/track"
)

func TestLapTrackerCompletesLapOnStartLineCrossing(t *testing.T) {
	tr := track.New(consts.DefaultTrackControlPoints, consts.TrackWidth)
	lap := NewLapTracker()
	lap.CurrentLap = 8
	lap.armed = true
	a, b := tr.StartLine()
	mid := geom.Vec2{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
	prev := mid.Sub(geom.Vec2{X: 0, Y: 50})
	curr := mid.Add(geom.Vec2{X: 0, Y: 50})
	completed, lapTime := lap.Update(1.0/60.0, tr, prev, curr, tr.Length()*0.6)
	if !completed {
		t.Fatalf("expected lap completion")
	}
	if lapTime <= 0 {
		t.Fatalf("lap time not recorded")
	}
	if lap.BestLap != lapTime {
		t.Fatalf("best lap not updated")
	}
}
