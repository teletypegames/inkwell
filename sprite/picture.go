package sprite

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"git.teletypegames.org/engines/inkwell/inkbase"
)

// Picture is what an image slot shows: a still or a sequence of frames cut
// from one sheet. [*Sprite] and [*SpriteAnimation] are Pictures, and every place
// the engine draws a picture other than a scene's background — a character's
// pose, an item, a scene layer above the background, a placed prop — takes
// one.
type Picture interface {
	// SheetAsset is the sheet the frames are cut from.
	SheetAsset() *inkbase.Asset
	// LayerAssets are further sheets the size of the sheet, cut into the
	// same frames and drawn over it in order; nil for a single sheet.
	LayerAssets() []*inkbase.Asset
	// ArtFacing is the way the artwork looks; a character facing the
	// other way is drawn mirrored.
	ArtFacing() Facing
	// FrameCount is the number of frames the picture plays; 1 for a still.
	FrameCount() int
	// FrameAt is the frame showing after elapsed seconds from the start,
	// as an index FrameRect takes.
	FrameAt(elapsed float64) int
	// FrameRect is where that frame is on the sheet img.
	FrameRect(img *ebiten.Image, frame int) image.Rectangle
	// Duration is one pass through the frames in seconds; 0 for a still.
	Duration() float64
}

var (
	_ Picture = (*Sprite)(nil)
	_ Picture = (*SpriteAnimation)(nil)
)

// CheckLayers reports [ErrLayerSize] for the first layer whose size is not
// sheet's, naming it by its index in layers; a zero size, a sheet or layer
// that could not be read, is skipped.
func CheckLayers(sheet image.Point, layers []image.Point) error {
	if sheet == (image.Point{}) {
		return nil
	}
	for i, l := range layers {
		if l != (image.Point{}) && l != sheet {
			return fmt.Errorf("%w: layer %d is %dx%d, the sheet %dx%d", ErrLayerSize, i, l.X, l.Y, sheet.X, sheet.Y)
		}
	}
	return nil
}
