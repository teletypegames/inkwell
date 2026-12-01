package inkwell

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// SceneFit is how a scene's layers are fitted to the screen; see
// [Game.SceneFit].
type SceneFit int

const (
	// FitStretch stretches every layer over the whole window, each axis on
	// its own, as a layer painted at the game's resolution expects. It is
	// the zero value.
	FitStretch SceneFit = iota
	// FitCover scales every layer by the same factor on both axes so that
	// it covers [Game.SceneArea], centred, and cuts off what falls outside
	// it: a picture of another shape keeps its proportions, and pixel art
	// painted at a fraction of the area grows with it.
	FitCover
)

// drawLayer paints one layer of a scene as g.SceneFit says.
func drawLayer(dst *ebiten.Image, g *Game, asset *Asset) {
	if g.SceneFit == FitCover {
		drawCover(dst, g, asset, g.SceneArea())
		return
	}
	drawFullScreen(dst, g, asset)
}

// drawCover paints asset over area at one scale for both axes, large enough
// to cover it, centred, and clipped to the area.
func drawCover(dst *ebiten.Image, g *Game, asset *Asset, area Rectangle) {
	if asset == nil || area.W <= 0 || area.H <= 0 {
		return
	}
	img := g.loaded.image(asset)
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w == 0 || h == 0 {
		return
	}
	scale, x, y := coverPlacement(w, h, area)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	clip := dst.SubImage(image.Rect(int(area.X), int(area.Y), int(area.X+area.W), int(area.Y+area.H))).(*ebiten.Image)
	clip.DrawImage(img, op)
}

// coverPlacement is the scale and the top-left corner that make a w×h image
// cover area at one scale for both axes, centred on it.
func coverPlacement(w, h int, area Rectangle) (scale, x, y float64) {
	scale = math.Max(area.W/float64(w), area.H/float64(h))
	return scale, area.X + (area.W-float64(w)*scale)/2, area.Y + (area.H-float64(h)*scale)/2
}
