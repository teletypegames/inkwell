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
	// as [Game.SceneFit] says; with [Game.SceneView] set it is laid over
	// the background's whole drawn rectangle instead, and scrolls with it.
	Asset *Asset
	// Picture is the plane as a [Sprite] or a [SpriteAnimation], animated on the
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
// plate over the scene. Everything is drawn CameraX to the left of its
// world position.
func drawScene(dst *ebiten.Image, g *Game, s *Scene) {
	layers := sortedLayers(s)
	geo := g.layersGeometry(layers)
	cam := g.cameraX
	next := 0
	paint := func() {
		layer := layers[next]
		switch {
		case layer.Picture != nil:
			drawPictureLayer(dst, g, layer.Picture, geo, cam)
		default:
			g.loaded.image(layer.Asset)
			if next == 0 || !g.loaded.isPlaceholder(layer.Asset) {
				if g.SceneView > 0 {
					drawPlacedLayer(dst, g, layer.Asset, geo, cam)
				} else {
					drawLayer(dst, g, layer.Asset)
				}
			}
		}
		next++
	}
	for next < len(layers) && layers[next].Z <= 0 {
		paint()
	}
	behind, cast, front := splitProps(g, s)
	for _, p := range behind {
		drawProp(dst, g, p, geo.sx, geo.sy, cam)
	}
	for _, e := range castOrder(sortedChars(g, s), cast) {
		if e.char != nil {
			drawCharacter(dst, g, e.char, cam)
		} else {
			drawProp(dst, g, e.prop, geo.sx, geo.sy, cam)
		}
	}
	for _, p := range front {
		drawProp(dst, g, p, geo.sx, geo.sy, cam)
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

// drawPlacedLayer paints a still layer over the background's whole drawn
// rectangle, CameraX cam to the left, as a scrolling scene draws every
// still layer; under FitCover it is clipped to the scene area.
func drawPlacedLayer(dst *ebiten.Image, g *Game, asset *Asset, geo sceneGeometry, cam float64) {
	if asset == nil || geo.w <= 0 || geo.h <= 0 {
		return
	}
	img := g.loaded.image(asset)
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w == 0 || h == 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(geo.worldWidth()/float64(w), float64(geo.h)*geo.sy/float64(h))
	op.GeoM.Translate(geo.x-cam, geo.y)
	drawClipped(dst, g, img, op)
}

// drawClipped draws img with op, clipped to the scene area under FitCover
// and over the whole of dst otherwise.
func drawClipped(dst *ebiten.Image, g *Game, img *ebiten.Image, op *ebiten.DrawImageOptions) {
	if g.SceneFit == FitCover {
		area := g.SceneArea()
		clip := dst.SubImage(image.Rect(int(area.X), int(area.Y), int(area.X+area.W), int(area.Y+area.H))).(*ebiten.Image)
		clip.DrawImage(img, op)
		return
	}
	dst.DrawImage(img, op)
}

// drawPictureLayer paints the current frame of an animated layer, its sheet
// and then each of the picture's own layers, at the
// background's placement geo, CameraX cam to the left, so a frame of the
// background's size covers it exactly; with no background the frame is
// fitted by its own size. Under FitCover it is clipped to the scene area.
// A placeholder sheet draws nothing.
func drawPictureLayer(dst *ebiten.Image, g *Game, p Picture, geo sceneGeometry, cam float64) {
	img, ok := g.pictureSheet(p)
	if !ok {
		return
	}
	r := p.FrameRect(img, p.FrameAt(g.sceneElapsed))
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return
	}
	if geo.w <= 0 || geo.h <= 0 {
		geo = placeScene(g.SceneFit, g.SceneView, r.Dx(), r.Dy(), g.Width, g.Height, g.SceneArea())
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(geo.sx, geo.sy)
	op.GeoM.Translate(geo.x-cam, geo.y)
	for _, sheet := range g.pictureSheets(p, img) {
		drawClipped(dst, g, sheet.SubImage(r).(*ebiten.Image), op)
	}
}
