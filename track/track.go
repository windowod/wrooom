package track

import (
	"math"

	"wroooom/consts"
	"wroooom/geom"
)

type Segment struct {
	A          geom.Vec2
	B          geom.Vec2
	Length     float64
	Cumulative float64
}

type Track struct {
	Centerline       []geom.Vec2
	LeftBoundary     []geom.Vec2
	RightBoundary    []geom.Vec2
	Segments         []Segment
	LengthTotal      float64
	Width            float64
	FinishA          geom.Vec2
	FinishB          geom.Vec2
	StartHeading     float64
	TurnIntensity    []float64
	TurnDirection    []float64
	PolylineForward  []geom.Vec2
	PolylineReverse  []geom.Vec2
	roadHalfWidth    float64
	offsetMiterLimit float64
}

type Nearest struct {
	Point       geom.Vec2
	Distance    float64
	Along       float64
	SegmentIdx  int
	SegmentT    float64
	InsideTrack bool
}

func New(points []geom.Vec2, width float64) *Track {
	if len(points) < 3 {
		panic("track: need at least 3 points")
	}
	points = scalePoints(points, consts.TrackLengthScale)
	t := &Track{
		Centerline:       append([]geom.Vec2(nil), points...),
		Width:            width,
		roadHalfWidth:    width / 2,
		offsetMiterLimit: 2.7,
	}
	t.build()
	return t
}

// build expands the control points into the smoothed closed track geometry.
func (t *Track) build() {
	t.Centerline = smoothClosedPolyline(t.Centerline, 12)
	t.Centerline = rotateStartToStraightestSegment(t.Centerline)
	n := len(t.Centerline)
	t.LeftBoundary = make([]geom.Vec2, n)
	t.RightBoundary = make([]geom.Vec2, n)
	t.TurnIntensity = make([]float64, n)
	t.TurnDirection = make([]float64, n)
	t.Segments = make([]Segment, n)
	var cumulative float64
	for i := 0; i < n; i++ {
		a := t.Centerline[i]
		b := t.Centerline[(i+1)%n]
		l := a.Distance(b)
		t.Segments[i] = Segment{A: a, B: b, Length: l, Cumulative: cumulative}
		cumulative += l
	}
	t.LengthTotal = cumulative
	for i := 0; i < n; i++ {
		prev := t.Centerline[(i-1+n)%n]
		cur := t.Centerline[i]
		next := t.Centerline[(i+1)%n]
		tangent := next.Sub(prev).Normalize()
		normal := tangent.PerpLeft()
		offset := normal.Scale(t.roadHalfWidth)
		t.LeftBoundary[i] = cur.Add(offset)
		t.RightBoundary[i] = cur.Sub(offset)
		in := cur.Sub(prev).Normalize()
		out := next.Sub(cur).Normalize()
		delta := angleDelta(in.Angle(), out.Angle())
		t.TurnIntensity[i] = math.Abs(delta)
		t.TurnDirection[i] = math.Copysign(1, delta)
	}
	startTangent := t.Centerline[1].Sub(t.Centerline[0]).Normalize()
	t.StartHeading = math.Atan2(startTangent.Y, startTangent.X)
	t.FinishA = t.LeftBoundary[0]
	t.FinishB = t.RightBoundary[0]
	t.PolylineForward = append([]geom.Vec2(nil), t.LeftBoundary...)
	for i := len(t.RightBoundary) - 1; i >= 0; i-- {
		t.PolylineForward = append(t.PolylineForward, t.RightBoundary[i])
	}
	t.PolylineReverse = make([]geom.Vec2, 0, len(t.PolylineForward))
	for i := len(t.PolylineForward) - 1; i >= 0; i-- {
		t.PolylineReverse = append(t.PolylineReverse, t.PolylineForward[i])
	}
}

// angleDelta returns the signed shortest angular difference between two headings.
func angleDelta(a, b float64) float64 {
	d := math.Mod(b-a+math.Pi, 2*math.Pi) - math.Pi
	if d < -math.Pi {
		d += 2 * math.Pi
	}
	return d
}

// NearestPoint finds the closest point on the track centerline to the supplied position.
func (t *Track) NearestPoint(p geom.Vec2) Nearest {
	best := Nearest{Distance: math.MaxFloat64}
	for i, seg := range t.Segments {
		candidate, tt := projectPoint(p, seg.A, seg.B)
		d := p.Distance(candidate)
		if d < best.Distance {
			best = Nearest{
				Point:      candidate,
				Distance:   d,
				Along:      seg.Cumulative + tt*seg.Length,
				SegmentIdx: i,
				SegmentT:   tt,
			}
		}
	}
	return best
}

// IsInsideTrack reports whether a point stays within the usable road margin.
func (t *Track) IsInsideTrack(p geom.Vec2, margin float64) bool {
	return t.NearestPoint(p).Distance <= t.roadHalfWidth-margin
}

// TrackMargin returns the half-width of the road surface.
func (t *Track) TrackMargin() float64 {
	return t.roadHalfWidth
}

// Length returns the total centerline length of the track.
func (t *Track) Length() float64 {
	return t.LengthTotal
}

// StartLine returns the two endpoints of the start/finish line.
func (t *Track) StartLine() (geom.Vec2, geom.Vec2) {
	return t.FinishA, t.FinishB
}

// StartPose returns the initial car position and heading.
func (t *Track) StartPose() (geom.Vec2, float64) {
	start := t.Centerline[0].Add(t.Centerline[1].Sub(t.Centerline[0]).Normalize().Scale(18))
	return start, t.StartHeading
}

// CrossesStartLine reports whether a movement segment intersects the start line.
func (t *Track) CrossesStartLine(prev, curr geom.Vec2) bool {
	a, b := t.StartLine()
	return segmentsIntersect(prev, curr, a, b)
}

func projectPoint(p, a, b geom.Vec2) (geom.Vec2, float64) {
	ab := b.Sub(a)
	abLen2 := ab.Dot(ab)
	if abLen2 == 0 {
		return a, 0
	}
	t := (p.Sub(a)).Dot(ab) / abLen2
	t = geom.Clamp(t, 0, 1)
	return a.Add(ab.Scale(t)), t
}

func segmentsIntersect(p1, p2, q1, q2 geom.Vec2) bool {
	o1 := orientation(p1, p2, q1)
	o2 := orientation(p1, p2, q2)
	o3 := orientation(q1, q2, p1)
	o4 := orientation(q1, q2, p2)
	return o1*o2 < 0 && o3*o4 < 0
}

func orientation(a, b, c geom.Vec2) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

func smoothClosedPolyline(points []geom.Vec2, samplesPerSegment int) []geom.Vec2 {
	if len(points) < 3 {
		return append([]geom.Vec2(nil), points...)
	}
	if samplesPerSegment < 1 {
		samplesPerSegment = 1
	}
	out := make([]geom.Vec2, 0, len(points)*samplesPerSegment)
	n := len(points)
	for i := 0; i < n; i++ {
		p0 := points[(i-1+n)%n]
		p1 := points[i]
		p2 := points[(i+1)%n]
		p3 := points[(i+2)%n]
		for s := 0; s < samplesPerSegment; s++ {
			t := float64(s) / float64(samplesPerSegment)
			out = append(out, catmullRom(p0, p1, p2, p3, t))
		}
	}
	return out
}

func catmullRom(p0, p1, p2, p3 geom.Vec2, t float64) geom.Vec2 {
	t2 := t * t
	t3 := t2 * t
	x := 0.5 * ((2 * p1.X) + (-p0.X+p2.X)*t + (2*p0.X-5*p1.X+4*p2.X-p3.X)*t2 + (-p0.X+3*p1.X-3*p2.X+p3.X)*t3)
	y := 0.5 * ((2 * p1.Y) + (-p0.Y+p2.Y)*t + (2*p0.Y-5*p1.Y+4*p2.Y-p3.Y)*t2 + (-p0.Y+3*p1.Y-3*p2.Y+p3.Y)*t3)
	return geom.Vec2{X: x, Y: y}
}

func scalePoints(points []geom.Vec2, factor float64) []geom.Vec2 {
	if factor == 1 || len(points) == 0 {
		return append([]geom.Vec2(nil), points...)
	}
	var sum geom.Vec2
	for _, p := range points {
		sum = sum.Add(p)
	}
	center := sum.Scale(1 / float64(len(points)))
	scaled := make([]geom.Vec2, len(points))
	for i, p := range points {
		scaled[i] = center.Add(p.Sub(center).Scale(factor))
	}
	return scaled
}

func rotateStartToStraightestSegment(points []geom.Vec2) []geom.Vec2 {
	if len(points) == 0 {
		return nil
	}
	bestIdx := 0
	bestTurn := math.MaxFloat64
	n := len(points)
	for i := 0; i < n; i++ {
		prev := points[(i-1+n)%n]
		cur := points[i]
		next := points[(i+1)%n]
		in := cur.Sub(prev).Normalize()
		out := next.Sub(cur).Normalize()
		turn := math.Abs(angleDelta(in.Angle(), out.Angle()))
		if turn < bestTurn {
			bestTurn = turn
			bestIdx = i
		}
	}
	rotated := make([]geom.Vec2, 0, n)
	rotated = append(rotated, points[bestIdx:]...)
	rotated = append(rotated, points[:bestIdx]...)
	return rotated
}
