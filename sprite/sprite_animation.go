package sprite

import (
	"errors"
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"git.teletypegames.org/engines/inkwell/inkbase"
)

// SpriteAnimation is a strip: phases drawn side by side at equal width in one
// row, as LibreSprite's and WarpEngine Paint's sheet export lays them out.
// Frames says how many phases the strip holds and FPS how fast they play;
// or Data names the Aseprite JSON exported beside the strip, and the frames,
// their rectangles and their own durations come from the file instead.
type SpriteAnimation struct {
	// Sheet is the strip.
	Sheet *inkbase.Asset
	// Frames is the number of phases on the strip, each the strip's width
	// divided by Frames wide and its full height tall; 0 or 1 is a still.
	Frames int
	// FPS is how many frames show a second; 0 holds the first frame.
	FPS float64
	// Mode is how the frames play: [PlayLoop] (the zero value), [PlayOnce]
	// or [PlayPingPong].
	Mode Playback
	// Faces is the way the artwork looks; a character facing the other way
	// is drawn mirrored.
	Faces Facing
	// Layers are further strips the size of Sheet, cut into the same frames
	// and drawn over it in order, on the same clock: a character's body,
	// clothes and eyes drawn as separate multi-phase PNGs.
	Layers []*inkbase.Asset

	// Data is the Aseprite JSON exported beside the strip. With it the
	// frames, their rectangles and their durations come from the file, and
	// Frames and FPS are ignored. The engine reads it on first use and
	// hands it to [SpriteAnimation.Bind].
	Data *inkbase.Asset
	// Tag plays only the frames of one frameTag in Data, in the tag's
	// direction, so one sheet can hold several poses. Empty plays every
	// frame in Data forward.
	Tag string

	sheet *SheetData
}

// Playback is how a [SpriteAnimation] plays its frames over time.
type Playback int

const (
	// PlayLoop starts over after the last frame; the zero value.
	PlayLoop Playback = iota
	// PlayOnce plays the frames once and holds the last.
	PlayOnce
	// PlayPingPong plays the frames forward, then back, and again, the
	// first and the last shown once per turn.
	PlayPingPong
)

// The errors [SpriteAnimation.Check] reports; compare with [errors.Is].
var (
	// ErrMissingTag is a Tag the bound Data has no frameTag for, or a Tag
	// on a SpriteAnimation with no Data.
	ErrMissingTag = errors.New("sprite: animation tag not in its data")
	// ErrStripWidth is a strip whose width Frames does not divide.
	ErrStripWidth = errors.New("sprite: strip width not a multiple of Frames")
	// ErrLayerSize is a layer sheet whose size is not its picture's Sheet's;
	// see [CheckLayers].
	ErrLayerSize = errors.New("sprite: layer not the size of its sheet")
)

// Bind hands the animation the parsed contents of its Data; the engine
// calls it on first use. A nil d unbinds it, and the animation plays as a
// strip again only if Data is nil.
func (a *SpriteAnimation) Bind(d *SheetData) { a.sheet = d }

// Bound reports whether the animation has its Data's contents, or needs
// none.
func (a *SpriteAnimation) Bound() bool { return a.Data == nil || a.sheet != nil }

// Check reports what is wrong with the animation against a sheet sheetW
// pixels wide: [ErrMissingTag] for a Tag its bound Data lacks, or a Tag
// with no Data, and [ErrStripWidth] for a strip (no Data) whose width
// Frames does not divide. A sheetW of 0 skips the width check, and an
// unbound Data skips the tag check.
func (a *SpriteAnimation) Check(sheetW int) error {
	if a.Tag != "" {
		if a.Data == nil {
			return fmt.Errorf("%w: tag %q but no Data", ErrMissingTag, a.Tag)
		}
		if a.sheet != nil {
			if _, ok := a.sheet.Tags[a.Tag]; !ok {
				return fmt.Errorf("%w: %q", ErrMissingTag, a.Tag)
			}
		}
	}
	if a.Data == nil && a.Frames > 1 && sheetW > 0 && sheetW%a.Frames != 0 {
		return fmt.Errorf("%w: %d pixels in %d frames", ErrStripWidth, sheetW, a.Frames)
	}
	return nil
}

// SheetAsset is the strip the frames are cut from; nil for a nil
// SpriteAnimation.
func (a *SpriteAnimation) SheetAsset() *inkbase.Asset {
	if a == nil {
		return nil
	}
	return a.Sheet
}

// LayerAssets is the animation's Layers, drawn over its Sheet in order;
// nil for a nil SpriteAnimation.
func (a *SpriteAnimation) LayerAssets() []*inkbase.Asset {
	if a == nil {
		return nil
	}
	return a.Layers
}

// ArtFacing is the way the artwork looks, its Faces.
func (a *SpriteAnimation) ArtFacing() Facing {
	if a == nil {
		return FacingRight
	}
	return a.Faces
}

// FrameCount is the number of frames the animation plays: Frames for a
// strip (1 for 0), the Tag's range or every frame of a bound Data, 1 while
// Data is not bound yet, and 0 for a nil SpriteAnimation.
func (a *SpriteAnimation) FrameCount() int {
	if a == nil {
		return 0
	}
	if a.Data == nil {
		return max(a.Frames, 1)
	}
	if a.sheet == nil {
		return 1
	}
	from, to, _ := a.span()
	return to - from + 1
}

// span is the frame range of bound Data the animation plays and its
// direction: the Tag's, or every frame forward when Tag is empty or
// missing.
func (a *SpriteAnimation) span() (from, to int, dir string) {
	if t, ok := a.sheet.Tags[a.Tag]; ok && a.Tag != "" {
		return t.From, t.To, t.Direction
	}
	return 0, len(a.sheet.Frames) - 1, DirForward
}

// passLen is the number of steps in one pass, a ping-pong tag counted
// there and back.
func (a *SpriteAnimation) passLen() int {
	n := a.FrameCount()
	if a.Data != nil && a.sheet != nil && n >= 2 {
		if _, _, dir := a.span(); dir == DirPingPong || dir == DirPingPongReverse {
			return 2*n - 2
		}
	}
	return n
}

// step is the sheet frame shown at step i of one pass.
func (a *SpriteAnimation) step(i int) int {
	if a.Data == nil || a.sheet == nil {
		return i
	}
	from, to, dir := a.span()
	n := to - from + 1
	switch dir {
	case DirReverse:
		return to - i
	case DirPingPong:
		if i < n {
			return from + i
		}
		return to - (i - n + 1)
	case DirPingPongReverse:
		if i < n {
			return to - i
		}
		return from + (i - n + 1)
	}
	return from + i
}

// stepTime is how long step i of one pass shows, in seconds.
func (a *SpriteAnimation) stepTime(i int) float64 {
	if a.Data == nil {
		if a.FPS <= 0 {
			return 0
		}
		return 1 / a.FPS
	}
	if a.sheet == nil {
		return 0
	}
	return a.sheet.Frames[a.step(i)].Duration
}

// Duration is one pass through the frames in seconds, a ping-pong tag
// counted there and back; 0 for a still or an animation that never
// advances. Mode does not change it.
func (a *SpriteAnimation) Duration() float64 {
	if a.FrameCount() <= 1 {
		return 0
	}
	total := 0.0
	for i := range a.passLen() {
		total += a.stepTime(i)
	}
	return total
}

// FrameAt is the sheet frame showing after elapsed seconds from the start,
// played as Mode says: looping, once and holding the last, or back and
// forth. A still, an FPS of 0, or Data whose durations are all 0 shows the
// first frame throughout.
func (a *SpriteAnimation) FrameAt(elapsed float64) int {
	if a == nil {
		return 0
	}
	n := a.passLen()
	if n <= 1 {
		return a.step(0)
	}
	total := a.Duration()
	if total <= 0 {
		return a.step(0)
	}
	elapsed = max(elapsed, 0)
	switch a.Mode {
	case PlayOnce:
		if elapsed >= total {
			return a.step(n - 1)
		}
		return a.step(a.walk(elapsed, n))
	case PlayPingPong:
		back := total - a.stepTime(0) - a.stepTime(n-1)
		elapsed = math.Mod(elapsed, total+back)
		if elapsed < total {
			return a.step(a.walk(elapsed, n))
		}
		elapsed -= total
		for i := n - 2; i > 0; i-- {
			if elapsed < a.stepTime(i) {
				return a.step(i)
			}
			elapsed -= a.stepTime(i)
		}
		return a.step(1)
	}
	return a.step(a.walk(math.Mod(elapsed, total), n))
}

// walk is the step of one pass of n steps showing at t seconds into it.
func (a *SpriteAnimation) walk(t float64, n int) int {
	for i := range n {
		d := a.stepTime(i)
		if t < d {
			return i
		}
		t -= d
	}
	return n - 1
}

// FrameRect is the rectangle of img that a sheet frame cuts out, clipped
// to img's bounds: for a strip, the frame-th of Frames equal columns of
// the full height; with bound Data, the frame's rectangle from the file.
// A frame out of range, or Data not bound yet, is the whole of img.
func (a *SpriteAnimation) FrameRect(img *ebiten.Image, frame int) image.Rectangle {
	return a.rectIn(img.Bounds(), frame)
}

func (a *SpriteAnimation) rectIn(b image.Rectangle, frame int) image.Rectangle {
	if a.Data == nil {
		return stripRect(b, a.Frames, frame)
	}
	if a.sheet == nil || frame < 0 || frame >= len(a.sheet.Frames) {
		return b
	}
	r := a.sheet.Frames[frame].Rect
	return image.Rect(b.Min.X+int(r.X), b.Min.Y+int(r.Y), b.Min.X+int(r.X+r.W), b.Min.Y+int(r.Y+r.H)).Intersect(b)
}

// stripRect is the frame-th of frames equal columns of b, each b's width
// divided by frames (rounded down) wide; frames below 2, or a frame out of
// range, is the whole of b.
func stripRect(b image.Rectangle, frames, frame int) image.Rectangle {
	if frames < 2 || frame < 0 || frame >= frames {
		return b
	}
	w := b.Dx() / frames
	return image.Rect(b.Min.X+frame*w, b.Min.Y, b.Min.X+(frame+1)*w, b.Max.Y)
}
