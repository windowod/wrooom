package game

import "wroooom/geom"

type Camera struct {
	Pos          geom.Vec2
	Zoom         float64
	ScreenWidth  float64
	ScreenHeight float64
}

// NewCamera builds a camera with the supplied viewport size and zoom.
func NewCamera(width, height int, zoom float64) Camera {
	return Camera{
		Zoom:         zoom,
		ScreenWidth:  float64(width),
		ScreenHeight: float64(height),
	}
}

// WorldToScreen converts a world-space point into screen coordinates.
func (c Camera) WorldToScreen(p geom.Vec2) (float32, float32) {
	x := (p.X-c.Pos.X)*c.Zoom + c.ScreenWidth/2
	y := (p.Y-c.Pos.Y)*c.Zoom + c.ScreenHeight/2
	return float32(x), float32(y)
}

// ScreenToWorld converts a screen coordinate back into world space.
func (c Camera) ScreenToWorld(x, y float64) geom.Vec2 {
	return geom.Vec2{
		X: (x-c.ScreenWidth/2)/c.Zoom + c.Pos.X,
		Y: (y-c.ScreenHeight/2)/c.Zoom + c.Pos.Y,
	}
}

// Follow eases the camera toward a target point with a small directional lead.
func (c *Camera) Follow(target geom.Vec2, lead geom.Vec2) {
	desired := target.Add(lead.Scale(0.35))
	c.Pos = c.Pos.Add(desired.Sub(c.Pos).Scale(0.08))
}
