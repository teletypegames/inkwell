package inkwell

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// Prop is a picture placed in a scene: a flickering lamp, a ticking clock,
// a lid that falls once. It animates on the time since the scene was
// entered, so a PlayOnce prop starts over on every visit. A prop is only
// drawn; a verb reaches it through a Hotspot over the same place.
type Prop struct {
	// Name tells the prop apart in log messages and errors.
	Name string
	// Picture is what the prop shows, a [Sprite] or a [SpriteAnimation]; it may
	// not be nil.
	Picture Picture
	// At is the prop's feet, the bottom centre of its box, in screen
	// pixels, as a character's position is: world coordinates in a
	// scrolling scene (see [Game.SceneView]), so the prop scrolls with the
	// picture.
	At Point
	// W and H are the drawn size. A zero one is the frame's own size on
	// that axis times the scene's picture scale on it: the factor the
	// background is fitted by, the same on both axes under FitCover and
	// each axis's own under FitStretch, so art drawn at the background's
	// scale needs no size.
	W, H float64
	// Z is the prop's depth: 0 sorts it with the cast by At.Y, a negative
	// Z draws it behind every character (over the layers at Z 0 and
	// below), and a positive Z in front of every character (under the
	// layers above 0). Props at the same depth keep their order.
	Z int
	// When, if set, draws the prop only while it holds.
	When Condition
}

// splitProps sorts the scene's props that are shown now — a Picture, and a
// When that holds or none — into the ones behind the cast, the ones sorted
// with it, and the ones in front, each back to front.
func splitProps(g *Game, s *Scene) (behind, cast, front []*Prop) {
	var ctx *Ctx
	for i := range s.Props {
		p := &s.Props[i]
		if p.Picture == nil {
			continue
		}
		if p.When != nil {
			if ctx == nil {
				ctx = g.makeCtx()
			}
			if !p.When.Eval(ctx) {
				continue
			}
		}
		switch {
		case p.Z < 0:
			behind = append(behind, p)
		case p.Z > 0:
			front = append(front, p)
		default:
			cast = append(cast, p)
		}
	}
	byZ := func(a, b *Prop) int { return a.Z - b.Z }
	slices.SortStableFunc(behind, byZ)
	slices.SortStableFunc(front, byZ)
	return behind, cast, front
}

// castEntry is one thing in the cast's drawing order: a character or a prop.
type castEntry struct {
	char *runtimeChar
	prop *Prop
}

// y is where the entry stands, the line it is sorted by.
func (e castEntry) y() float64 {
	if e.char != nil {
		return e.char.pos.Y
	}
	return e.prop.At.Y
}

// castOrder merges the characters, already back to front, with the props
// at Z 0, back to front by Y; at the same Y a character is drawn before a
// prop.
func castOrder(chars []*runtimeChar, props []*Prop) []castEntry {
	out := make([]castEntry, 0, len(chars)+len(props))
	for _, c := range chars {
		out = append(out, castEntry{char: c})
	}
	for _, p := range props {
		out = append(out, castEntry{prop: p})
	}
	slices.SortStableFunc(out, func(a, b castEntry) int {
		switch {
		case a.y() < b.y():
			return -1
		case a.y() > b.y():
			return 1
		}
		return 0
	})
	return out
}

// propSize is the size a prop is drawn at for a frame fw×fh: W and H, or
// for a zero one the frame's size on that axis times the picture scale
// sx or sy.
func propSize(p *Prop, fw, fh int, sx, sy float64) (w, h float64) {
	w, h = p.W, p.H
	if w == 0 {
		w = float64(fw) * sx
	}
	if h == 0 {
		h = float64(fh) * sy
	}
	return w, h
}

// drawProp paints a prop's current frame with its feet at At, CameraX cam
// to the left, sized by propSize with the picture scale sx, sy. A
// placeholder sheet draws nothing.
func drawProp(dst *ebiten.Image, g *Game, p *Prop, sx, sy, cam float64) {
	img, ok := g.pictureSheet(p.Picture)
	if !ok {
		return
	}
	r := p.Picture.FrameRect(img, p.Picture.FrameAt(g.sceneElapsed))
	w, h := propSize(p, r.Dx(), r.Dy(), sx, sy)
	drawPicture(dst, g, p.Picture, g.sceneElapsed, p.Picture.ArtFacing(), p.At.X-cam-w/2, p.At.Y-h, w, h)
}
