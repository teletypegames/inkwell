package inkwell

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io"

	"github.com/hajimehoshi/ebiten/v2"

	iwsprite "git.teletypegames.org/engines/inkwell/sprite"
)

// AssetManager is the registry of a game's Assets, keyed by name; see
// [Manager].
type AssetManager = Manager[*Asset]

// loadedAssets is the runtime cache for decoded image/audio resources.
// The Asset structs in the manager remain immutable spec; this is where
// the actual *ebiten.Image bytes live, lazily decoded on first access.
type loadedAssets struct {
	images             map[*Asset]*ebiten.Image
	placeholders       map[*Asset]bool
	sheets             map[*Asset]sheetLoad
	checked            map[*SpriteAnimation]bool
	layerFaults        map[*Asset]bool
	missing            *ebiten.Image
	defaultW, defaultH int
}

func newLoadedAssets(w, h int) *loadedAssets {
	return &loadedAssets{
		images:       make(map[*Asset]*ebiten.Image),
		placeholders: make(map[*Asset]bool),
		sheets:       make(map[*Asset]sheetLoad),
		checked:      make(map[*SpriteAnimation]bool),
		layerFaults:  make(map[*Asset]bool),
		defaultW:     w,
		defaultH:     h,
	}
}

// image loads an asset's picture once and hands back the same *ebiten.Image
// after. An asset that cannot be read, or a nil one, gets a flat placeholder
// coloured from its name, so a missing file shows rather than crashes.
func (la *loadedAssets) image(a *Asset) *ebiten.Image {
	if a == nil {
		if la.missing == nil {
			la.missing = placeholderImage("", la.defaultW, la.defaultH)
		}
		return la.missing
	}
	if img, ok := la.images[a]; ok {
		return img
	}
	img := loadImageFile(a.Path)
	if img == nil {
		img = placeholderImage(a.Name+a.Path, la.defaultW, la.defaultH)
		la.placeholders[a] = true
	}
	la.images[a] = img
	return img
}

func (la *loadedAssets) isPlaceholder(a *Asset) bool {
	return a == nil || la.placeholders[a]
}

// sheetLoad is the outcome of reading one Aseprite JSON file.
type sheetLoad struct {
	data *iwsprite.SheetData
	err  error
}

// sheetData reads and parses a SpriteAnimation's Data once, through openAsset
// so AssetFS applies, and hands back the same result after. A file that
// cannot be read or parsed is an error, logged the first time.
func (la *loadedAssets) sheetData(a *Asset) (*iwsprite.SheetData, error) {
	if l, ok := la.sheets[a]; ok {
		return l.data, l.err
	}
	var l sheetLoad
	raw, err := readAsset(a.Path)
	if err == nil {
		var d iwsprite.SheetData
		d, err = iwsprite.ParseAseprite(raw)
		l.data = &d
	}
	if err != nil {
		l = sheetLoad{err: fmt.Errorf("sheet data %q: %w", a.Name, err)}
		logf("%v", l.err)
	}
	la.sheets[a] = l
	return l.data, l.err
}

// bindAnimation hands anim the contents of its Data if it has Data and is
// not bound yet; an unreadable file leaves it unbound, playing its first
// frame as the whole sheet.
func (la *loadedAssets) bindAnimation(anim *SpriteAnimation) {
	if anim.Bound() {
		return
	}
	if d, err := la.sheetData(anim.Data); err == nil {
		anim.Bind(d)
	}
}

// readAsset reads a whole asset file through openAsset.
func readAsset(path string) ([]byte, error) {
	f, err := openAsset(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// imageWidth is the width of the picture at path read from its header
// alone, or 0 when it cannot be read.
func imageWidth(path string) int {
	return imageSize(path).X
}

// imageSize is the size of the picture at path read from its header alone,
// or the zero point when it cannot be read.
func imageSize(path string) image.Point {
	f, err := openAsset(path)
	if err != nil {
		return image.Point{}
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return image.Point{}
	}
	return image.Pt(cfg.Width, cfg.Height)
}

func loadImageFile(path string) *ebiten.Image {
	f, err := openAsset(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return ebiten.NewImageFromImage(src)
}

// placeholderImage creates a deterministic colored rectangle for missing
// assets so the game still runs without art on disk.
func placeholderImage(seed string, w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	h32 := fnv.New32a()
	_, _ = h32.Write([]byte(seed))
	sum := h32.Sum32()
	c := color.RGBA{
		R: 60 + uint8(sum&0x7F),
		G: 60 + uint8((sum>>8)&0x7F),
		B: 60 + uint8((sum>>16)&0x7F),
		A: 255,
	}
	img.Fill(c)
	return img
}
