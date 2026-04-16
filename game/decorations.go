package game

import (
	"image/color"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"wroooom/consts"
	"wroooom/geom"
	"wroooom/track"
)

type treePlacement struct {
	Pos     geom.Vec2
	Scale   float64
	Variant int
}

type grandstandPlacement struct {
	Center  geom.Vec2
	Heading float64
	Side    float64
	Width   float64
	Depth   float64
	Rows    int
	Tone    float64
}

type straightRun struct {
	Start int
	End   int
	Count int
}

// buildDecorations creates the decorative tree and grandstand placements for a track.
func buildDecorations(t *track.Track) ([]treePlacement, []grandstandPlacement) {
	return buildTreePlacements(t), buildGrandstandPlacements(t)
}

// buildTreePlacements scatters tree clusters along the outside of the track.
func buildTreePlacements(t *track.Track) []treePlacement {
	if len(t.Segments) == 0 {
		return nil
	}
	var out []treePlacement
	along := consts.TreeClusterSpacing * 0.45
	clusterIdx := 0
	for along < t.Length() {
		base, tangent := pointAtDistance(t, along)
		normal := tangent.PerpLeft().Normalize()
		clusterSeed := hash01(base.X*0.011, base.Y*0.011)
		side := 1.0
		if clusterIdx%2 == 1 {
			side = -1.0
		}
		treeCount := 2 + int(clusterSeed*2)
		for i := 0; i < treeCount; i++ {
			localSeed := hash01(base.X+float64(i)*19.3, base.Y-float64(i)*11.7)
			offset := t.TrackMargin() + consts.TreeOffsetBase + localSeed*consts.TreeOffsetJitter + float64(i)*9.5
			lateral := side * offset
			shift := (localSeed - 0.5) * 22.0
			pos := base.Add(normal.Scale(lateral)).Add(tangent.Scale(shift))
			scale := 0.78 + localSeed*0.62
			out = append(out, treePlacement{
				Pos:     pos,
				Scale:   scale,
				Variant: (clusterIdx + i) % 3,
			})
		}
		along += consts.TreeClusterSpacing + (clusterSeed-0.5)*consts.TreeClusterJitter
		clusterIdx++
	}
	return out
}

// buildGrandstandPlacements selects the longest straight sections and places stands beside them.
func buildGrandstandPlacements(t *track.Track) []grandstandPlacement {
	runs := straightRuns(t.TurnIntensity, 0.035, consts.GrandstandMinRunSegments)
	if len(runs) == 0 {
		return nil
	}
	sort.SliceStable(runs, func(i, j int) bool {
		return runs[i].Count > runs[j].Count
	})
	limit := 2
	if len(runs) < limit {
		limit = len(runs)
	}
	out := make([]grandstandPlacement, 0, limit*2)
	for i := 0; i < limit; i++ {
		run := runs[i]
		mid := run.Start + run.Count/2
		if mid >= len(t.Segments) {
			mid = len(t.Segments) - 1
		}
		seg := t.Segments[mid]
		center := seg.A.Add(seg.B.Sub(seg.A).Scale(0.5))
		tangent := seg.B.Sub(seg.A).Normalize()
		normal := tangent.PerpLeft().Normalize()
		seed := hash01(center.X*0.009, center.Y*0.009)
		width := consts.GrandstandWidth * (0.90 + seed*0.18)
		depth := consts.GrandstandDepth * (0.88 + seed*0.16)
		rows := consts.GrandstandRowCount + int(seed*2)
		for _, side := range []float64{-1, 1} {
			offset := t.TrackMargin() + consts.GrandstandBaseOffset + seed*24.0
			out = append(out, grandstandPlacement{
				Center:  center.Add(normal.Scale(side * offset)),
				Heading: tangent.Angle(),
				Side:    side,
				Width:   width * (0.96 + 0.07*math.Abs(side)),
				Depth:   depth,
				Rows:    rows,
				Tone:    0.74 + seed*0.16,
			})
		}
	}
	return out
}

// straightRuns groups consecutive track segments whose turn intensity stays under the limit.
func straightRuns(intensities []float64, maxIntensity float64, minSegments int) []straightRun {
	var runs []straightRun
	start := -1
	for i, intensity := range intensities {
		if intensity <= maxIntensity {
			if start == -1 {
				start = i
			}
			continue
		}
		if start != -1 {
			count := i - start
			if count >= minSegments {
				runs = append(runs, straightRun{Start: start, End: i - 1, Count: count})
			}
			start = -1
		}
	}
	if start != -1 {
		count := len(intensities) - start
		if count >= minSegments {
			runs = append(runs, straightRun{Start: start, End: len(intensities) - 1, Count: count})
		}
	}
	return runs
}

// pointAtDistance returns the track point and tangent at the requested distance.
func pointAtDistance(t *track.Track, along float64) (geom.Vec2, geom.Vec2) {
	if len(t.Segments) == 0 {
		return geom.Vec2{}, geom.Vec2{X: 1}
	}
	total := t.Length()
	if total > 0 {
		along = math.Mod(along, total)
		if along < 0 {
			along += total
		}
	}
	for _, seg := range t.Segments {
		if along < seg.Cumulative {
			continue
		}
		end := seg.Cumulative + seg.Length
		if along <= end || seg == t.Segments[len(t.Segments)-1] {
			tt := 0.0
			if seg.Length > 0 {
				tt = (along - seg.Cumulative) / seg.Length
			}
			tt = geom.Clamp(tt, 0, 1)
			point := seg.A.Add(seg.B.Sub(seg.A).Scale(tt))
			tangent := seg.B.Sub(seg.A).Normalize()
			if tangent.Length() == 0 {
				tangent = geom.Vec2{X: 1}
			}
			return point, tangent
		}
	}
	last := t.Segments[len(t.Segments)-1]
	tangent := last.B.Sub(last.A).Normalize()
	if tangent.Length() == 0 {
		tangent = geom.Vec2{X: 1}
	}
	return last.B, tangent
}

// drawSceneDecorations renders all non-track scenery in back-to-front order.
func drawSceneDecorations(dst *ebiten.Image, cam Camera, trees []treePlacement, stands []grandstandPlacement, assets renderAssets) {
	drawGrandstands(dst, cam, stands, assets)
	drawTrees(dst, cam, trees, assets)
}

// drawTrackTexture adds subtle asphalt speckle within the road surface.
func drawTrackTexture(dst *ebiten.Image, t *track.Track, cam Camera) {
	minWorld := cam.ScreenToWorld(0, 0)
	maxWorld := cam.ScreenToWorld(cam.ScreenWidth, cam.ScreenHeight)
	minX := math.Min(minWorld.X, maxWorld.X) - consts.AsphaltTextureStep*2
	maxX := math.Max(minWorld.X, maxWorld.X) + consts.AsphaltTextureStep*2
	minY := math.Min(minWorld.Y, maxWorld.Y) - consts.AsphaltTextureStep*2
	maxY := math.Max(minWorld.Y, maxWorld.Y) + consts.AsphaltTextureStep*2

	step := consts.AsphaltTextureStep
	for y := math.Floor(minY/step) * step; y <= maxY; y += step {
		rowShift := (hash01(0, y*0.021) - 0.5) * step * 0.55
		for x := math.Floor(minX/step)*step + rowShift; x <= maxX; x += step {
			p := geom.Vec2{X: x, Y: y}
			nearest := t.NearestPoint(p)
			if nearest.Distance > t.TrackMargin()-1.5 {
				continue
			}
			shade := hash01(x*0.083, y*0.083)
			alpha := uint8(12 + shade*26)
			base := uint8(42 + shade*11)
			clr := color.RGBA{R: base, G: base + 1, B: base + 4, A: alpha}
			sx, sy := cam.WorldToScreen(p)
			size := consts.AsphaltTextureSpeckleMin + shade*(consts.AsphaltTextureSpeckleMax-consts.AsphaltTextureSpeckleMin)
			px := float64(size * cam.Zoom)
			ebitenutil.DrawRect(dst, float64(sx)-px/2, float64(sy)-px/2, px, px, clr)
			if shade > 0.72 {
				seg := t.Segments[nearest.SegmentIdx]
				dir := seg.B.Sub(seg.A).Normalize()
				if dir.Length() == 0 {
					dir = geom.Vec2{X: 1}
				}
				l := 2.5 + shade*4.5
				p1 := nearest.Point.Sub(dir.Scale(l * 0.5))
				p2 := nearest.Point.Add(dir.Scale(l * 0.5))
				x1, y1 := cam.WorldToScreen(p1)
				x2, y2 := cam.WorldToScreen(p2)
				vector.StrokeLine(dst, x1, y1, x2, y2, float32(0.75+shade*0.7), color.RGBA{R: 36, G: 37, B: 39, A: 78}, true)
			}
		}
	}
}

// drawTrees draws every tree placement with the matching sprite variant.
func drawTrees(dst *ebiten.Image, cam Camera, trees []treePlacement, assets renderAssets) {
	for _, tree := range trees {
		drawTree(dst, cam, tree, assets)
	}
}

// drawTree draws one tree sprite using its world-space size and anchor point.
func drawTree(dst *ebiten.Image, cam Camera, tree treePlacement, assets renderAssets) {
	scale := tree.Scale
	worldWidth := (consts.TreeCanopyRadius*2.2 + consts.TreeTrunkWidth*1.4) * scale
	worldHeight := (consts.TreeCanopyRadius*3.0 + consts.TreeTrunkHeight*1.3) * scale
	sprite := assets.trees[tree.Variant%len(assets.trees)]
	drawWorldSpriteAnchored(dst, cam, sprite, geom.Vec2{X: 48, Y: 104}, tree.Pos, 0, worldWidth, worldHeight, false)
}

// drawGrandstands draws every grandstand placement.
func drawGrandstands(dst *ebiten.Image, cam Camera, stands []grandstandPlacement, assets renderAssets) {
	for _, stand := range stands {
		drawGrandstand(dst, cam, stand, assets)
	}
}

// drawGrandstand draws a single grandstand, mirroring it for the left side of the track.
func drawGrandstand(dst *ebiten.Image, cam Camera, stand grandstandPlacement, assets renderAssets) {
	mirror := stand.Side < 0
	szW := stand.Width * (0.98 + 0.06*stand.Tone)
	szH := stand.Depth * (0.96 + 0.04*stand.Tone)
	drawWorldSpriteCentered(dst, cam, assets.grandstand, stand.Center, stand.Heading, szW, szH, mirror)
}

func hash01(x, y float64) float64 {
	n := math.Sin(x*12.9898+y*78.233) * 43758.5453123
	return n - math.Floor(n)
}
