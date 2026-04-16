package game

import (
	"wroooom/geom"
)

type ghostSample struct {
	Pos     geom.Vec2
	Heading float64
}

func (g *Game) recordGhostSample() {
	g.currentLapGhost = append(g.currentLapGhost, ghostSample{
		Pos:     g.carState.Position,
		Heading: g.carState.Heading,
	})
}

func (g *Game) resetGhostLap() {
	g.currentLapGhost = g.currentLapGhost[:0]
}

func (g *Game) captureBestGhost(lapTime, previousBest float64) {
	if lapTime <= 0 {
		return
	}
	if previousBest != 0 && lapTime >= previousBest {
		return
	}
	g.bestLapGhost = append(g.bestLapGhost[:0], g.currentLapGhost...)
}

func (g *Game) ghostSampleAtCurrentLap() (ghostSample, bool) {
	if len(g.bestLapGhost) == 0 {
		return ghostSample{}, false
	}
	idx := int((g.lap.CurrentLap - 1e-9) / frameDT)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(g.bestLapGhost) {
		idx = len(g.bestLapGhost) - 1
	}
	return g.bestLapGhost[idx], true
}
