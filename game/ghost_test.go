package game

import (
	"testing"

	"wroooom/geom"
	"wroooom/race"
)

func TestCaptureBestGhostCopiesCurrentLap(t *testing.T) {
	g := &Game{
		currentLapGhost: []ghostSample{
			{Pos: geom.Vec2{X: 1, Y: 2}, Heading: 0.1},
			{Pos: geom.Vec2{X: 3, Y: 4}, Heading: 0.2},
		},
	}

	g.captureBestGhost(12.3, 0)

	if len(g.bestLapGhost) != 2 {
		t.Fatalf("expected 2 ghost samples, got %d", len(g.bestLapGhost))
	}
	if g.bestLapGhost[0].Pos.X != 1 || g.bestLapGhost[1].Pos.X != 3 {
		t.Fatalf("ghost samples not copied correctly: %+v", g.bestLapGhost)
	}

	g.currentLapGhost[0].Pos.X = 99
	if g.bestLapGhost[0].Pos.X == 99 {
		t.Fatalf("best lap ghost should not share backing storage with current lap samples")
	}
}

func TestGhostSampleAtCurrentLapClampsToLastFrame(t *testing.T) {
	g := &Game{
		lap: race.LapTracker{CurrentLap: frameDT * 10},
		bestLapGhost: []ghostSample{
			{Pos: geom.Vec2{X: 1}, Heading: 0.1},
			{Pos: geom.Vec2{X: 2}, Heading: 0.2},
		},
	}

	sample, ok := g.ghostSampleAtCurrentLap()
	if !ok {
		t.Fatal("expected ghost sample")
	}
	if sample.Pos.X != 2 {
		t.Fatalf("expected last ghost sample, got %+v", sample)
	}
}
