package sprite

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"git.teletypegames.org/engines/inkwell/inkbase"
)

// Sprite is a picture or a sequence of them: a sheet, and the frames cut
// from it. No Frames means the whole sheet is the one frame, so a still
// item and a walking character are the same type — one has one frame, the
// other has eight and a FrameTime.
type Sprite struct {
	Sheet *inkbase.Asset
	// Frames are rectangles on the sheet, in playing order. Empty means one
	// frame, the sheet itself.
	Frames []inkbase.Rectangle
	// FrameTime is how long one frame shows, in seconds. 0 with several
	// frames shows the first and never advances.
	FrameTime float64
	// Loop starts over after the last frame; off, the last frame holds.
	Loop bool
	// Faces is the way the artwork looks. A character walking the other way
	// is drawn mirrored, so one sheet serves both directions.
	Faces Facing
	// Layers are further sheets the size of Sheet, cut by the same Frames
	// and drawn over it in order: a still built from several PNGs, or a
	// sequence whose parts are drawn on separate sheets.
	Layers []*inkbase.Asset
}

// Facing is left or right; the sheet is drawn as it is when the character
// faces the way the sheet does, and mirrored otherwise.
type Facing int

const (
	// FacingRight is artwork that looks to the right; the zero value.
	FacingRight Facing = iota
	// FacingLeft is artwork that looks to the left.
	FacingLeft
)

// Pose is what a character is doing, as far as its sprite is concerned. The
// engine picks it: Walk while moving, Talk while its line is up, Wait after
// standing still a while, Idle otherwise — or whatever SetPose held. A pose
// a character has no Sprite for falls back to Idle, and a character with no
// Idle is drawn as the placeholder figure.
type Pose int

const (
	// PoseIdle is standing still; the fallback for every other pose.
	PoseIdle Pose = iota
	// PoseWalk is moving along a path.
	PoseWalk
	// PoseTalk is speaking a line.
	PoseTalk
	// PoseWait is standing still for longer than [WaitAfter].
	PoseWait
)

// WaitAfter is how long a character stands still before Wait replaces Idle.
const WaitAfter = 8.0

// FrameCount is the number of frames in the sprite: len(Frames), 1 when
// Frames is empty, and 0 for a nil Sprite.
func (s *Sprite) FrameCount() int {
	if s == nil {
		return 0
	}
	if len(s.Frames) == 0 {
		return 1
	}
	return len(s.Frames)
}

// FrameAt is the frame showing after elapsed seconds from the start.
func (s *Sprite) FrameAt(elapsed float64) int {
	count := s.FrameCount()
	if count <= 1 || s.FrameTime <= 0 {
		return 0
	}
	frame := int(elapsed / s.FrameTime)
	if s.Loop {
		return frame % count
	}
	if frame >= count {
		return count - 1
	}
	return frame
}

// FrameRect is the rectangle of img that frame cuts out, clipped to img's
// bounds. With no Frames, or a frame index out of range, it is the whole of
// img.
func (s *Sprite) FrameRect(img *ebiten.Image, frame int) image.Rectangle {
	if len(s.Frames) == 0 || frame < 0 || frame >= len(s.Frames) {
		return img.Bounds()
	}
	r := s.Frames[frame]
	return image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H)).Intersect(img.Bounds())
}

// SheetAsset is the sheet the sprite's frames are cut from; nil for a nil
// Sprite.
func (s *Sprite) SheetAsset() *inkbase.Asset {
	if s == nil {
		return nil
	}
	return s.Sheet
}

// LayerAssets is the sprite's Layers, drawn over its Sheet in order; nil
// for a nil Sprite.
func (s *Sprite) LayerAssets() []*inkbase.Asset {
	if s == nil {
		return nil
	}
	return s.Layers
}

// ArtFacing is the way the sprite's artwork looks, its Faces.
func (s *Sprite) ArtFacing() Facing {
	if s == nil {
		return FacingRight
	}
	return s.Faces
}

// Duration is one pass through the frames in seconds: FrameTime times the
// frame count, and 0 for a still or a sprite with no FrameTime.
func (s *Sprite) Duration() float64 {
	if s.FrameCount() <= 1 || s.FrameTime <= 0 {
		return 0
	}
	return s.FrameTime * float64(s.FrameCount())
}
