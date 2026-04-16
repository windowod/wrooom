package race

import (
	"wroooom/consts"
	"wroooom/geom"
	"wroooom/track"
)

type LapTracker struct {
	CurrentLap float64
	BestLap    float64
	armed      bool
}

func NewLapTracker() LapTracker {
	return LapTracker{}
}

func (l *LapTracker) ResetCurrent() {
	l.CurrentLap = 0
	l.armed = false
}

func (l *LapTracker) Update(dt float64, t *track.Track, prevPos, curPos geom.Vec2, progress float64) (completed bool, lapTime float64) {
	l.CurrentLap += dt
	if !l.armed && progress >= consts.FinishArmDistance {
		l.armed = true
	}
	if l.armed && t.CrossesStartLine(prevPos, curPos) {
		completed = true
		lapTime = l.CurrentLap
		if lapTime > 0 && (l.BestLap == 0 || lapTime < l.BestLap) {
			l.BestLap = lapTime
		}
		l.ResetCurrent()
	}
	return completed, lapTime
}
