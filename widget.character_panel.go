package inkwell

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// CharStat is one (Label, VarKey) row rendered inside a CharacterPanel.
// VarKey is read from g.State.Var; the value is fmt.Sprint'd verbatim.
type CharStat struct {
	Label  Text
	VarKey string
}

// CharacterPanel is a small floating panel that shows portrait + stats for
// one registered character. The panel auto-hides when the character isn't
// listed as an actor in the current scene, so the same panel registration
// works across scenes.
type CharacterPanel struct {
	Name      string
	When      Condition
	Bounds    Rectangle
	Character *Character
	Title     Text // "PLAYER", "NPC", role badge
	Stats     []CharStat
}

// GetName returns the name the panel is registered under.
func (c *CharacterPanel) GetName() string { return c.Name }

// VisibleWhen returns the condition that switches the panel on; nil means
// always.
func (c *CharacterPanel) VisibleWhen() Condition { return c.When }

// Layer puts the panel on [LayerHUD].
func (c *CharacterPanel) Layer() Layer { return LayerHUD }

// Tick does nothing; the panel only displays.
func (c *CharacterPanel) Tick(ctx *UICtx) {}

// Draw paints the panel in Bounds: the character's portrait on the left,
// then the Title, the character's display name and one "Label: value" line
// per stat. It draws nothing when Character is nil or not in the current
// scene.
func (c *CharacterPanel) Draw(dst *ebiten.Image, ctx *UICtx) {
	g := gameOfUI(ctx)
	if c.Character == nil || !g.CharacterInScene(c.Character) {
		return
	}
	th := g.Theme()
	b := c.Bounds

	vector.DrawFilledRect(dst, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), th.CharacterPanelBG, false)
	vector.StrokeRect(dst, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), 1, th.CharacterPanelBorder, false)

	// portrait box on the left
	portraitW := 22.0
	px := b.X + 2
	py := b.Y + 2
	drawCharacterPortrait(dst, g, c.Character, px, py, portraitW, b.H-4)

	// text column
	tx := int(b.X + portraitW + 6)
	ty := int(b.Y) + 1

	if title := c.Title.String(); title != "" {
		g.DrawText(dst, title, tx, ty, th.CharacterPanelTitle)
		ty += 10
	}

	g.DrawText(dst, c.Character.DisplayName().String(), tx, ty, th.StatusText)
	ty += 10

	for _, st := range c.Stats {
		v := g.State.Var(st.VarKey)
		line := fmt.Sprintf("%s: %v", st.Label.String(), v)
		g.DrawText(dst, line, tx, ty, th.StatusText)
		ty += 10
	}
}

// BlocksClickAt reports whether p falls inside Bounds while the panel is
// shown, that is while its character is in the current scene.
func (c *CharacterPanel) BlocksClickAt(ctx *UICtx, p Point) bool {
	g := gameOfUI(ctx)
	if c.Character == nil || !g.CharacterInScene(c.Character) {
		return false
	}
	return c.Bounds.Contains(p)
}

// drawCharacterPortrait renders a tiny version of the character's
// placeholder shape (or sprite if available) inside the panel.
func drawCharacterPortrait(dst *ebiten.Image, g *Game, c *Character, x, y, w, h float64) {
	if drawPicture(dst, g, c.Poses[PoseIdle], 0, FacingRight, x, y, w, h) {
		return
	}
	bodyCol := color.RGBA{200, 200, 200, 255}
	if rgba, ok := c.SpeechColor.(color.RGBA); ok {
		bodyCol = rgba
	}
	if c.W > c.H && c.W > 0 {
		drawQuadrupedPlaceholder(dst, x, y, w, h, bodyCol)
	} else {
		drawHumanoidPlaceholder(dst, x, y, w, h, bodyCol)
	}
}
