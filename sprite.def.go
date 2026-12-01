package inkwell

import (
	"github.com/hajimehoshi/ebiten/v2"

	iwsprite "git.teletypegames.org/engines/inkwell/sprite"
)

// Sprite is a picture or a sequence of them cut from one sheet; see
// [iwsprite.Sprite].
type Sprite = iwsprite.Sprite

// Facing is which way a character looks, left or right; see
// [iwsprite.Facing].
type Facing = iwsprite.Facing

// Picture is what an image slot shows, a still or a sequence of frames:
// a [Sprite] or a [SpriteAnimation]; see [iwsprite.Picture].
type Picture = iwsprite.Picture

// SpriteAnimation is a strip of equal-width phases, timed in code or by the
// Aseprite JSON beside it; see [iwsprite.SpriteAnimation].
type SpriteAnimation = iwsprite.SpriteAnimation

// Playback is how a SpriteAnimation plays its frames over time; see
// [iwsprite.Playback].
type Playback = iwsprite.Playback

// Pose is what a character is doing as far as its sprite is concerned; see
// [iwsprite.Pose].
type Pose = iwsprite.Pose

// The facings and the poses a character is drawn in, and the ways an
// SpriteAnimation plays.
const (
	FacingRight = iwsprite.FacingRight // looking right
	FacingLeft  = iwsprite.FacingLeft  // looking left

	PoseIdle = iwsprite.PoseIdle // standing; the fallback for a pose with no sprite
	PoseWalk = iwsprite.PoseWalk // moving
	PoseTalk = iwsprite.PoseTalk // while its line is up
	PoseWait = iwsprite.PoseWait // after standing still a while

	PlayLoop     = iwsprite.PlayLoop     // start over after the last frame
	PlayOnce     = iwsprite.PlayOnce     // play once and hold the last frame
	PlayPingPong = iwsprite.PlayPingPong // play forward, then back
)

// waitAfter re-exports the constant so root files (character.pose.go) keep
// their lowercase spelling.
const waitAfter = iwsprite.WaitAfter

// drawPicture paints the frame of p showing after elapsed seconds into the
// box at x, y of w by h, mirrored when facing is not the way the artwork
// looks. It reports false when there is nothing to draw — no picture, or a
// sheet that could not be read — so the caller can fall back to a
// placeholder.
func drawPicture(dst *ebiten.Image, g *Game, p Picture, elapsed float64, facing Facing, x, y, w, h float64) bool {
	img, ok := g.pictureSheet(p)
	if !ok {
		return false
	}
	r := p.FrameRect(img, p.FrameAt(elapsed))
	fw, fh := r.Dx(), r.Dy()
	if fw <= 0 || fh <= 0 {
		return false
	}
	sub := img.SubImage(r).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{}
	if facing != p.ArtFacing() {
		op.GeoM.Scale(-w/float64(fw), h/float64(fh))
		op.GeoM.Translate(x+w, y)
	} else {
		op.GeoM.Scale(w/float64(fw), h/float64(fh))
		op.GeoM.Translate(x, y)
	}
	dst.DrawImage(sub, op)
	return true
}

// pictureSheet is p's sheet, loaded, with a SpriteAnimation's Data bound and the
// animation checked against the sheet once (a fault is logged, not fatal).
// It reports false for a nil picture, a nil sheet or a placeholder sheet.
func (g *Game) pictureSheet(p Picture) (*ebiten.Image, bool) {
	if p == nil {
		return nil, false
	}
	a := p.SheetAsset()
	if a == nil {
		return nil, false
	}
	img := g.loaded.image(a)
	if g.loaded.isPlaceholder(a) {
		return nil, false
	}
	if anim, ok := p.(*SpriteAnimation); ok {
		g.loaded.bindAnimation(anim)
		if !g.loaded.checked[anim] {
			g.loaded.checked[anim] = true
			if err := anim.Check(img.Bounds().Dx()); err != nil {
				logf("animation %q: %v", a.Name, err)
			}
		}
	}
	return img, true
}
