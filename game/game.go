package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"

	"wroooom/consts"
	"wroooom/geom"
	"wroooom/physics"
	"wroooom/race"
	"wroooom/track"
)

var whiteImage = ebiten.NewImage(3, 3)
var whiteSubImage = whiteImage.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)

const frameDT = 1.0 / 60.0
const hudScale = 2.0

func init() {
	whiteImage.Fill(color.White)
}

type Game struct {
	track           *track.Track
	carModel        physics.Model
	carState        physics.State
	lap             race.LapTracker
	lastPos         geom.Vec2
	controls        physics.Controls
	carWidth        float64
	carLength       float64
	camera          Camera
	assets          renderAssets
	currentLapGhost []ghostSample
	bestLapGhost    []ghostSample
	trees           []treePlacement
	stands          []grandstandPlacement
}

// Run configures the window and starts the game loop.
func Run() error {
	ebiten.SetWindowSize(consts.ScreenWidth, consts.ScreenHeight)
	ebiten.SetWindowTitle("Wroooom")
	g := New()
	return ebiten.RunGame(g)
}

// New builds a fully initialized game instance with track, physics, camera, and sprites.
func New() *Game {
	t := track.New(consts.DefaultTrackControlPoints, consts.TrackWidth)
	startPos, startHeading := t.StartPose()
	model := physics.NewModel()
	state := physics.NewState(startPos, startHeading)
	trees, stands := buildDecorations(t)
	return &Game{
		track:     t,
		carModel:  model,
		carState:  state,
		lap:       race.NewLapTracker(),
		lastPos:   startPos,
		carWidth:  consts.CarWidth,
		carLength: consts.CarLength,
		trees:     trees,
		stands:    stands,
		assets:    newRenderAssets(),
		camera: Camera{
			Pos:          startPos,
			Zoom:         consts.CameraZoom,
			ScreenWidth:  float64(consts.ScreenWidth),
			ScreenHeight: float64(consts.ScreenHeight),
		},
	}
}

// Update advances the simulation by one fixed timestep.
func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	g.controls = physics.Controls{
		Throttle: keyValue(ebiten.KeyW),
		Brake:    brakeValue(),
		Steer:    keyValue(ebiten.KeyD) - keyValue(ebiten.KeyA),
	}

	prevPos := g.carState.Position
	g.carState = g.carModel.Step(g.carState, g.controls, frameDT)
	lead := geom.FromAngle(g.carState.Heading).Scale(consts.CameraLeadDistance)
	g.camera.Follow(g.carState.Position, lead)

	if !g.track.IsInsideTrack(g.carState.Position, g.carWidth*0.48) {
		startPos, startHeading := g.track.StartPose()
		g.carState = physics.NewState(startPos, startHeading)
		g.lap.ResetCurrent()
		g.lastPos = startPos
		g.resetGhostLap()
		g.camera.Pos = startPos
		return nil
	}

	progress := g.track.NearestPoint(g.carState.Position).Along
	prevBest := g.lap.BestLap
	completed, lapTime := g.lap.Update(frameDT, g.track, prevPos, g.carState.Position, progress)
	g.recordGhostSample()
	if completed {
		g.captureBestGhost(lapTime, prevBest)
		g.resetGhostLap()
	}
	g.lastPos = g.carState.Position
	return nil
}

// Draw renders the current frame.
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 22, G: 94, B: 41, A: 255})
	drawSceneDecorations(screen, g.camera, g.trees, g.stands, g.assets)
	g.drawTrack(screen)
	g.drawGhost(screen)
	g.drawCar(screen)
	g.drawHUD(screen)
}

// Layout reports the logical screen size used by Ebiten.
func (g *Game) Layout(_, _ int) (int, int) {
	return consts.ScreenWidth, consts.ScreenHeight
}

// drawTrack paints the road, surface texture, curbs, and start line.
func (g *Game) drawTrack(screen *ebiten.Image) {
	drawPolygon(screen, g.track.PolylineForward, g.camera, color.RGBA{R: consts.AsphaltColor[0], G: consts.AsphaltColor[1], B: consts.AsphaltColor[2], A: consts.AsphaltColor[3]}, true)
	drawTrackTexture(screen, g.track, g.camera)
	drawCurbs(screen, g.track, g.camera)
	drawFinishLine(screen, g.track, g.camera)
}

// drawCar renders the top-down car sprite using the current physics heading.
func (g *Game) drawCar(screen *ebiten.Image) {
	drawWorldSpriteCentered(screen, g.camera, g.assets.car, g.carState.Position, g.carState.Heading+consts.CarRenderHeadingOffset, g.carLength, g.carWidth, false)
}

// drawGhost renders the best-lap shadow car at the current lap time.
func (g *Game) drawGhost(screen *ebiten.Image) {
	sample, ok := g.ghostSampleAtCurrentLap()
	if !ok {
		return
	}
	drawWorldSpriteCenteredTinted(screen, g.camera, g.assets.car, sample.Pos, sample.Heading+consts.CarRenderHeadingOffset, g.carLength, g.carWidth, false, 0.28)
}

// drawHUD writes the lap timer, gear, and speed overlay.
func (g *Game) drawHUD(screen *ebiten.Image) {
	hud := fmt.Sprintf("Lap: %.2fs\nBest: %.2fs\nGear: %d\nSpeed: %.0f px/s",
		g.lap.CurrentLap,
		g.lap.BestLap,
		g.carState.Gear,
		g.carState.Velocity.Length(),
	)
	hudBounds := text.BoundString(basicfont.Face7x13, hud)
	pad := 4
	hudImg := ebiten.NewImage(hudBounds.Dx()+pad*2, hudBounds.Dy()+pad*2)
	text.Draw(hudImg, hud, basicfont.Face7x13, pad-hudBounds.Min.X, pad-hudBounds.Min.Y, color.White)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(hudScale, hudScale)
	op.GeoM.Translate(float64(screen.Bounds().Dx())-consts.HudPadding-float64(hudImg.Bounds().Dx())*hudScale, consts.HudPadding)
	screen.DrawImage(hudImg, op)
}

// keyValue turns a pressed key into a 1.0/0.0 control signal.
func keyValue(key ebiten.Key) float64 {
	if ebiten.IsKeyPressed(key) {
		return 1
	}
	return 0
}

// brakeValue gives Space full brake priority and keeps S as a weaker fallback.
func brakeValue() float64 {
	if ebiten.IsKeyPressed(ebiten.KeySpace) {
		return 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		return 0.75
	}
	return 0
}

// drawPolygon fills a closed world-space polygon after transforming it into screen space.
func drawPolygon(dst *ebiten.Image, points []geom.Vec2, cam Camera, clr color.Color, antialias bool) {
	path := vector.Path{}
	if len(points) == 0 {
		return
	}
	x, y := cam.WorldToScreen(points[0])
	path.MoveTo(x, y)
	for _, p := range points[1:] {
		x, y := cam.WorldToScreen(p)
		path.LineTo(x, y)
	}
	path.Close()
	vs, is := path.AppendVerticesAndIndicesForFilling(nil, nil)
	for i := range vs {
		setVertexColor(&vs[i], clr)
	}
	op := &ebiten.DrawTrianglesOptions{AntiAlias: antialias, FillRule: ebiten.FillRuleNonZero}
	dst.DrawTriangles(vs, is, whiteSubImage, op)
}

// drawFinishLine draws the start/finish line across the track width.
func drawFinishLine(dst *ebiten.Image, t *track.Track, cam Camera) {
	a, b := t.StartLine()
	ax, ay := cam.WorldToScreen(a)
	bx, by := cam.WorldToScreen(b)
	vector.StrokeLine(dst, ax, ay, bx, by, float32(5*cam.Zoom), color.White, true)
}

// drawCurbs paints curb segments only on meaningful turns.
func drawCurbs(dst *ebiten.Image, t *track.Track, cam Camera) {
	for i := 0; i < len(t.Centerline); i++ {
		next := (i + 1) % len(t.Centerline)
		if t.TurnIntensity[i] < 0.12 {
			continue
		}
		useLeft := t.TurnDirection[i] < 0
		points := t.RightBoundary
		if useLeft {
			points = t.LeftBoundary
		}
		ax, ay := cam.WorldToScreen(points[i])
		bx, by := cam.WorldToScreen(points[next])
		baseWidth := float32(consts.CurbWidth * cam.Zoom)
		drawCurbSegment(dst, ax, ay, bx, by, baseWidth, i, useLeft)
		if t.TurnIntensity[i] > 0.42 {
			outer := t.LeftBoundary
			if useLeft {
				outer = t.RightBoundary
			}
			ox1, oy1 := cam.WorldToScreen(outer[i])
			ox2, oy2 := cam.WorldToScreen(outer[next])
			drawCurbSegment(dst, ox1, oy1, ox2, oy2, baseWidth*0.72, i+1, !useLeft)
		}
	}
}

// drawCurbSegment paints one alternating curb segment in either red or white.
func drawCurbSegment(dst *ebiten.Image, x0, y0, x1, y1 float32, width float32, phase int, redOn bool) {
	clr := color.RGBA{R: 238, G: 238, B: 238, A: 255}
	if (phase%2 == 0) == redOn {
		clr = color.RGBA{R: 218, G: 34, B: 44, A: 255}
	}
	vector.StrokeLine(dst, x0, y0, x1, y1, width, clr, true)
}

// setVertexColor writes a uniform RGBA color into an Ebiten vertex.
func setVertexColor(v *ebiten.Vertex, clr color.Color) {
	r, g, b, a := clr.RGBA()
	v.ColorR = float32(r) / 0xffff
	v.ColorG = float32(g) / 0xffff
	v.ColorB = float32(b) / 0xffff
	v.ColorA = float32(a) / 0xffff
}
