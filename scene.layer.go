package inkwell

import (
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// SceneLayer is one plane of a scene's picture at a depth Z. The cast
// stands at 0, so a negative Z is behind every character and a positive Z
// is in front.
type SceneLayer struct {
	// Asset is the plane as a still image, fitted to the screen on its own
	// as [Game.SceneFit] says.
	Asset *Asset
	// Picture is the plane as a [Sprite] or an [Animation], animated on the
	// time since the scene was entered; it wins over Asset. Its frames are
	// fitted exactly as the background is — at the background image's scale
	// and corner — so a frame the background's size lies over it pixel for
	// pixel. The lowest layer, the background, may not have one.
	Picture Picture
	Z       int
}

// sortedLayers is a scene's layers back to front.
func sortedLayers(s *Scene) []SceneLayer {
	out := slices.Clone(s.Layers)
	slices.SortStableFunc(out, func(a, b SceneLayer) int {
		return a.Z - b.Z
	})
	return out
}

// drawScene paints the picture and its cast: the layers behind the
// characters, the props behind them, then the characters and the props at
// Z 0 back to front by Y, then the props in front and the layers in front.
// The lowest layer is the picture, and a missing file there is the usual
// named placeholder; a missing layer above it is a missing piece of
// transparency, which is nothing, so it is skipped rather than painted as a
// plate over the scene.
func drawScene(dst *ebiten.Image, g *Game, s *Scene) {
	layers := sortedLayers(s)
	bgW, bgH := backgroundSize(g, layers)
	next := 0
	paint := func() {
		layer := layers[next]
		switch {
		case layer.Picture != nil:
			drawPictureLayer(dst, g, layer.Picture, bgW, bgH)
		default:
			g.loaded.image(layer.Asset)
			if next == 0 || !g.loaded.isPlaceholder(layer.Asset) {
				drawLayer(dst, g, layer.Asset)
			}
		}
		next++
	}
	for next < len(layers) && layers[next].Z <= 0 {
		paint()
	}
	sx, sy, _, _ := fitPlacement(g.SceneFit, bgW, bgH, g.Width, g.Height, g.SceneArea())
	behind, cast, front := splitProps(g, s)
	for _, p := range behind {
		drawProp(dst, g, p, sx, sy)
	}
	for _, e := range castOrder(sortedChars(g, s), cast) {
		if e.char != nil {
			drawCharacter(dst, g, e.char)
		} else {
			drawProp(dst, g, e.prop, sx, sy)
		}
	}
	for _, p := range front {
		drawProp(dst, g, p, sx, sy)
	}
	for next < len(layers) {
		paint()
	}
}

// backgroundSize is the size of the scene's lowest layer's image, the
// reference every animated layer and prop is scaled by; 0, 0 when there is
// no layer or the lowest has no Asset.
func backgroundSize(g *Game, layers []SceneLayer) (w, h int) {
	if len(layers) == 0 || layers[0].Asset == nil {
		return 0, 0
	}
	b := g.loaded.image(layers[0].Asset).Bounds()
	return b.Dx(), b.Dy()
}

// fitPlacement is how a w×h background is fitted to the screen: the scale
// on each axis and the background's top-left corner. FitStretch stretches
// it over the winW×winH window, each axis on its own; FitCover scales both
// axes by the one factor that covers area, centred on it. A zero size
// fits at scale 1 at the corner of the window (FitStretch) or the area
// (FitCover).
func fitPlacement(fit SceneFit, w, h, winW, winH int, area Rectangle) (sx, sy, x, y float64) {
	if fit == FitCover {
		if w <= 0 || h <= 0 {
			return 1, 1, area.X, area.Y
		}
		scale, x, y := coverPlacement(w, h, area)
		return scale, scale, x, y
	}
	if w <= 0 || h <= 0 {
		return 1, 1, 0, 0
	}
	return float64(winW) / float64(w), float64(winH) / float64(h), 0, 0
}

// drawPictureLayer paints the current frame of an animated layer at the
// background's placement, so a frame of the background's size covers it
// exactly; with no background size the frame is fitted by its own. Under
// FitCover it is clipped to the scene area. A placeholder sheet draws
// nothing.
func drawPictureLayer(dst *ebiten.Image, g *Game, p Picture, bgW, bgH int) {
	img, ok := g.pictureSheet(p)
	if !ok {
		return
	}
	r := p.FrameRect(img, p.FrameAt(g.sceneElapsed))
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return
	}
	if bgW <= 0 || bgH <= 0 {
		bgW, bgH = r.Dx(), r.Dy()
	}
	area := g.SceneArea()
	sx, sy, x, y := fitPlacement(g.SceneFit, bgW, bgH, g.Width, g.Height, area)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(sx, sy)
	op.GeoM.Translate(x, y)
	sub := img.SubImage(r).(*ebiten.Image)
	if g.SceneFit == FitCover {
		clip := dst.SubImage(image.Rect(int(area.X), int(area.Y), int(area.X+area.W), int(area.Y+area.H))).(*ebiten.Image)
		clip.DrawImage(sub, op)
		return
	}
	dst.DrawImage(sub, op)
}
