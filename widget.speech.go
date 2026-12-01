package inkwell

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// SpeechBubble renders the line set by the Say action above the speaking
// character (or at FallbackY if the speaker is not on screen).
type SpeechBubble struct {
	Name      string
	When      Condition
	MaxWidth  int
	Padding   int
	OffsetY   int
	FallbackY int
}

// GetName returns the name the bubble is registered under.
func (s *SpeechBubble) GetName() string { return s.Name }

// VisibleWhen returns the condition that switches the bubble on; nil means
// always.
func (s *SpeechBubble) VisibleWhen() Condition { return s.When }

// Layer puts the bubble on [LayerSpeech], over the scene and the HUD.
func (s *SpeechBubble) Layer() Layer { return LayerSpeech }

// Tick does nothing; the game sets and clears the line, the bubble only
// shows it.
func (s *SpeechBubble) Tick(ctx *UICtx) {}

// Draw paints the current line, wrapped to MaxWidth (200 when zero) on a
// backdrop with Padding (3 when zero), centred OffsetY pixels above the
// speaker's head — where it is drawn, in a scrolled scene — and kept on
// screen, in the speaker's speech colour. A
// speaker not drawn in the current scene — not in its cast, or hidden with
// [Hide] — gets the bubble at the screen's centre with its
// bottom at FallbackY (14 when zero). It draws nothing when no line is
// being said.
func (s *SpeechBubble) Draw(dst *ebiten.Image, ctx *UICtx) {
	g := gameOfUI(ctx)
	sp := g.speech
	if !sp.Active {
		return
	}
	maxW := s.MaxWidth
	if maxW <= 0 {
		maxW = 200
	}
	pad := s.Padding
	if pad <= 0 {
		pad = 3
	}
	lines := WrapText(sp.Text, maxW)
	w := 0
	for _, ln := range lines {
		if t := TextWidth(ln); t > w {
			w = t
		}
	}
	w += pad * 2
	h := len(lines)*16 + pad*2

	// position above speaker if known
	cx, cy := g.Width/2, s.FallbackY
	if cy == 0 {
		cy = 14
	}
	if c, ok := g.shownChar(sp.Speaker); ok {
		cx = int(c.pos.X - g.cameraX)
		cy = int(c.pos.Y-c.def.H) - s.OffsetY
	}
	x := cx - w/2
	y := cy - h
	if x < 2 {
		x = 2
	}
	if x+w > g.Width-2 {
		x = g.Width - 2 - w
	}
	if y < 2 {
		y = 2
	}

	th := g.Theme()
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(w), float32(h), th.SpeechBubbleBG, false)

	textCol := g.SpeechColor(sp.Speaker, th.SpeechDefaultText)
	for i, ln := range lines {
		g.DrawText(dst, ln, x+pad, y+pad+i*16-2, textCol)
	}
}
