package game

import (
	"bytes"
	"embed"
	"image"
	_ "image/png"

	"github.com/hajimehoshi/ebiten/v2"

	"wroooom/geom"
)

//go:embed assets/*.png
var embeddedAssets embed.FS

type renderAssets struct {
	car        *ebiten.Image
	trees      [3]*ebiten.Image
	grandstand *ebiten.Image
}

// newRenderAssets loads the embedded sprites used by the scene renderer.
func newRenderAssets() renderAssets {
	return renderAssets{
		car:        mustLoadEmbeddedImage("assets/car.png"),
		trees:      [3]*ebiten.Image{mustLoadEmbeddedImage("assets/tree-0.png"), mustLoadEmbeddedImage("assets/tree-1.png"), mustLoadEmbeddedImage("assets/tree-2.png")},
		grandstand: mustLoadEmbeddedImage("assets/grandstand.png"),
	}
}

// mustLoadEmbeddedImage decodes a PNG sprite from the embedded asset bundle.
func mustLoadEmbeddedImage(name string) *ebiten.Image {
	data, err := embeddedAssets.ReadFile(name)
	if err != nil {
		panic(err)
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	return ebiten.NewImageFromImage(src)
}

// drawWorldSpriteCentered draws a world-space sprite using its center as the anchor point.
func drawWorldSpriteCentered(dst *ebiten.Image, cam Camera, img *ebiten.Image, center geom.Vec2, heading float64, worldWidth, worldHeight float64, mirrorX bool) {
	sx, sy := cam.WorldToScreen(center)
	drawSprite(dst, img, sx, sy, heading, worldWidth, worldHeight, float64(img.Bounds().Dx())/2, float64(img.Bounds().Dy())/2, mirrorX, cam.Zoom)
}

// drawWorldSpriteCenteredTinted draws a centered sprite with a uniform alpha tint.
func drawWorldSpriteCenteredTinted(dst *ebiten.Image, cam Camera, img *ebiten.Image, center geom.Vec2, heading float64, worldWidth, worldHeight float64, mirrorX bool, alpha float32) {
	sx, sy := cam.WorldToScreen(center)
	drawSpriteTinted(dst, img, sx, sy, heading, worldWidth, worldHeight, float64(img.Bounds().Dx())/2, float64(img.Bounds().Dy())/2, mirrorX, cam.Zoom, alpha)
}

// drawWorldSpriteAnchored draws a world-space sprite from an arbitrary image anchor.
func drawWorldSpriteAnchored(dst *ebiten.Image, cam Camera, img *ebiten.Image, anchor geom.Vec2, worldPos geom.Vec2, heading float64, worldWidth, worldHeight float64, mirrorX bool) {
	sx, sy := cam.WorldToScreen(worldPos)
	drawSprite(dst, img, sx, sy, heading, worldWidth, worldHeight, anchor.X, anchor.Y, mirrorX, cam.Zoom)
}

// drawWorldSpriteAnchoredTinted draws a world-space sprite from an arbitrary anchor with alpha tint.
func drawWorldSpriteAnchoredTinted(dst *ebiten.Image, cam Camera, img *ebiten.Image, anchor geom.Vec2, worldPos geom.Vec2, heading float64, worldWidth, worldHeight float64, mirrorX bool, alpha float32) {
	sx, sy := cam.WorldToScreen(worldPos)
	drawSpriteTinted(dst, img, sx, sy, heading, worldWidth, worldHeight, anchor.X, anchor.Y, mirrorX, cam.Zoom, alpha)
}

// drawSprite applies world scaling, rotation, mirroring, and anchoring in one place.
func drawSprite(dst *ebiten.Image, img *ebiten.Image, screenX, screenY float32, heading float64, worldWidth, worldHeight, anchorX, anchorY float64, mirrorX bool, zoom float64) {
	drawSpriteTinted(dst, img, screenX, screenY, heading, worldWidth, worldHeight, anchorX, anchorY, mirrorX, zoom, 1)
}

// drawSpriteTinted applies world scaling, rotation, mirroring, anchoring, and alpha tint.
func drawSpriteTinted(dst *ebiten.Image, img *ebiten.Image, screenX, screenY float32, heading float64, worldWidth, worldHeight, anchorX, anchorY float64, mirrorX bool, zoom float64, alpha float32) {
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-anchorX, -anchorY)
	scaleX := worldWidth / float64(img.Bounds().Dx()) * zoom
	scaleY := worldHeight / float64(img.Bounds().Dy()) * zoom
	if mirrorX {
		scaleX = -scaleX
	}
	op.GeoM.Scale(scaleX, scaleY)
	op.GeoM.Rotate(heading)
	op.GeoM.Translate(float64(screenX), float64(screenY))
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(img, op)
}
