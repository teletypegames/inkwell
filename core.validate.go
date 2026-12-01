package inkwell

import (
	"errors"
	"fmt"
	"image"
	"io/fs"

	iwsprite "git.teletypegames.org/engines/inkwell/sprite"
)

// Validate cross-checks what the types cannot: that the game has somewhere
// to open, that a Stage which holds has somewhere to go, and that the
// active theme is registered. A reference to a scene, an item or a dialog
// is a pointer now, so an unknown name is a compile error rather than one
// of these.
func (g *Game) Validate() error {
	if g.StartScene == nil || !g.SceneManager.Has(g.StartScene.Name) {
		return fmt.Errorf("%w: %v", ErrNoStartScene, entityName(g.StartScene))
	}
	if g.StartStage == nil || !g.StageManager.Has(g.StartStage.Name) {
		return fmt.Errorf("%w: %v", ErrNoStartStage, entityName(g.StartStage))
	}
	for _, stage := range g.StageManager.All() {
		if stage.Hold > 0 && stage.Next == nil {
			return fmt.Errorf("%w: stage %q holds %gs but names no Next", ErrUnknownStage, stage.Name, stage.Hold)
		}
		if stage.Next != nil && !g.StageManager.Has(stage.Next.Name) {
			return fmt.Errorf("%w: stage %q next %q is not registered", ErrUnknownStage, stage.Name, stage.Next.Name)
		}
	}
	for _, s := range g.SceneManager.All() {
		for _, a := range g.sceneActors(s) {
			if a.Character == nil || !g.CharacterManager.Has(a.Character.Name) {
				return fmt.Errorf("%w: scene %q actor %v", ErrUnknownCharacter, s.Name, entityName(a.Character))
			}
		}
		for _, e := range s.Exits {
			if e.To != nil && !g.SceneManager.Has(e.To.Name) {
				return fmt.Errorf("%w: scene %q exit to an unregistered scene", ErrUnknownScene, s.Name)
			}
		}
	}
	if err := g.validatePictures(); err != nil {
		return err
	}
	if g.Player != nil && !g.CharacterManager.Has(g.Player.Name) {
		return fmt.Errorf("%w: player %q", ErrUnknownCharacter, g.Player.Name)
	}
	for _, a := range g.AchievementManager.All() {
		if a.When == nil {
			return fmt.Errorf("inkwell: achievement %q names no When", a.Name)
		}
	}
	if g.activeTheme == "" || !g.ThemeManager.Has(g.activeTheme) {
		return fmt.Errorf("inkwell: no active theme (got %q)", g.activeTheme)
	}
	return nil
}

// validatePictures checks every picture the game draws: no animated
// background layer, with SceneView set no background wider than three
// times SceneView, no Prop without a Picture, and every SpriteAnimation checked
// against its files (see checkPicture).
func (g *Game) validatePictures() error {
	if g.SceneView < 0 {
		return fmt.Errorf("%w: SceneView %d is negative", ErrBadPicture, g.SceneView)
	}
	for _, s := range g.SceneManager.All() {
		layers := sortedLayers(s)
		if err := g.checkSceneWidth(layers); err != nil {
			return fmt.Errorf("%w: scene %q: %w", ErrBadPicture, s.Name, err)
		}
		for i, l := range layers {
			if i == 0 && l.Picture != nil {
				return fmt.Errorf("%w: scene %q: the background layer (Z %d) is a Picture; it must be a still Asset", ErrBadPicture, s.Name, l.Z)
			}
			if err := g.checkPicture(l.Picture); err != nil {
				return fmt.Errorf("%w: scene %q layer Z %d: %w", ErrBadPicture, s.Name, l.Z, err)
			}
		}
		for _, p := range s.Props {
			if p.Picture == nil {
				return fmt.Errorf("%w: scene %q prop %q has no Picture", ErrBadPicture, s.Name, p.Name)
			}
			if err := g.checkPicture(p.Picture); err != nil {
				return fmt.Errorf("%w: scene %q prop %q: %w", ErrBadPicture, s.Name, p.Name, err)
			}
		}
	}
	for _, c := range g.CharacterManager.All() {
		for pose, p := range c.Poses {
			if err := g.checkPicture(p); err != nil {
				return fmt.Errorf("%w: character %q pose %d: %w", ErrBadPicture, c.Name, pose, err)
			}
		}
	}
	for _, it := range g.ItemManager.All() {
		if err := g.checkPicture(it.Sprite); err != nil {
			return fmt.Errorf("%w: item %q: %w", ErrBadPicture, it.Name, err)
		}
	}
	return nil
}

// checkPicture checks a picture against its files: every layer sheet must
// be the size of the sheet, both read from the image headers (see
// checkAnimation for what a SpriteAnimation must also pass). A file that
// does not exist is not an error here — it is drawn as a placeholder, like
// any missing asset, and a missing layer is left out.
func (g *Game) checkPicture(p Picture) error {
	if p == nil {
		return nil
	}
	if layers := p.LayerAssets(); len(layers) > 0 && p.SheetAsset() != nil {
		sizes := make([]image.Point, len(layers))
		for i, l := range layers {
			if l != nil {
				sizes[i] = imageSize(l.Path)
			}
		}
		if err := iwsprite.CheckLayers(imageSize(p.SheetAsset().Path), sizes); err != nil {
			return err
		}
	}
	return g.checkAnimation(p)
}

// checkAnimation checks a SpriteAnimation against its files: its Data is
// read and bound, and must parse; its Tag must be in the Data; and a
// strip's width, read from the image header, must divide into Frames.
// Anything that is not a SpriteAnimation passes.
func (g *Game) checkAnimation(p Picture) error {
	anim, ok := p.(*SpriteAnimation)
	if !ok || anim == nil {
		return nil
	}
	if anim.Data != nil && !anim.Bound() {
		d, err := g.loaded.sheetData(anim.Data)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if d != nil {
			anim.Bind(d)
		}
	}
	width := 0
	if anim.Sheet != nil {
		width = imageWidth(anim.Sheet.Path)
	}
	return anim.Check(width)
}

// maxSceneViews is how many times SceneView a scrolling background may be
// wide.
const maxSceneViews = 3

// checkSceneWidth checks, with SceneView set, that the background — the
// lowest layer's Asset — is at most maxSceneViews times SceneView wide,
// reading the width from the image header. A file that cannot be read is
// not an error here; it is drawn as a placeholder.
func (g *Game) checkSceneWidth(layers []SceneLayer) error {
	if g.SceneView <= 0 || len(layers) == 0 || layers[0].Asset == nil {
		return nil
	}
	if w := imageWidth(layers[0].Asset.Path); w > maxSceneViews*g.SceneView {
		return fmt.Errorf("background %q is %d px wide, more than %d×SceneView (%d px)", layers[0].Asset.Name, w, maxSceneViews, maxSceneViews*g.SceneView)
	}
	return nil
}

func entityName(named Named) string {
	if named == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%q", named.GetName())
}
