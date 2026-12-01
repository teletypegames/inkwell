package inkwell

import (
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	iwsprite "git.teletypegames.org/engines/inkwell/sprite"
)

func TestPropsSortWithTheCastByY(t *testing.T) {
	g := NewGame("t", 320, 200)
	paul := &Character{Name: "paul"}
	guard := &Character{Name: "guard"}
	g.CharacterManager.Register(paul)
	g.CharacterManager.Register(guard)
	pic := &SpriteAnimation{Sheet: &Asset{Name: "p"}}
	s := &Scene{
		Name:   "street",
		Actors: []SceneActor{{Character: paul, At: Point{X: 10, Y: 150}}, {Character: guard, At: Point{X: 50, Y: 100}}},
		Props: []Prop{
			{Name: "lamp", Picture: pic, At: Point{Y: 120}},
			{Name: "sign", Picture: pic, At: Point{Y: 10}, Z: 2},
			{Name: "crate", Picture: pic, At: Point{Y: 150}},
			{Name: "neon", Picture: pic, At: Point{Y: 300}, Z: -1},
			{Name: "far", Picture: pic, At: Point{Y: 300}, Z: -3},
			{Name: "hidden", Picture: pic, When: Given{Flag: "never"}},
			{Name: "empty"},
		},
	}
	g.SceneManager.Register(s)
	g.currentScene = "street"
	g.placeActors("street")

	behind, cast, front := splitProps(g, s)
	names := func(ps []*Prop) []string {
		var out []string
		for _, p := range ps {
			out = append(out, p.Name)
		}
		return out
	}
	if got := names(behind); !reflect.DeepEqual(got, []string{"far", "neon"}) {
		t.Errorf("behind %v", got)
	}
	if got := names(front); !reflect.DeepEqual(got, []string{"sign"}) {
		t.Errorf("front %v", got)
	}
	var order []string
	for _, e := range castOrder(sortedChars(g, s), cast) {
		if e.char != nil {
			order = append(order, e.char.def.Name)
		} else {
			order = append(order, e.prop.Name)
		}
	}
	if want := []string{"guard", "lamp", "paul", "crate"}; !reflect.DeepEqual(order, want) {
		t.Errorf("cast order %v, want %v", order, want)
	}

	g.State.SetFlag("never")
	if _, cast, _ := splitProps(g, s); len(cast) != 3 {
		t.Errorf("When holding: %d props in the cast, want 3", len(cast))
	}
}

func TestPictureScaleFollowsTheBackground(t *testing.T) {
	area := Rectangle{X: 0, Y: 20, W: 640, H: 242}
	geo := placeScene(FitCover, 0, 320, 150, 640, 360, area)
	sx, sy, x, y := geo.sx, geo.sy, geo.x, geo.y
	if sx != 2 || sy != 2 || x != 0 || y != 20-29 {
		t.Fatalf("cover: scale %v,%v at (%v, %v), want 2,2 at (0, -9)", sx, sy, x, y)
	}
	geo = placeScene(FitStretch, 0, 320, 150, 640, 360, area)
	sx, sy, x, y = geo.sx, geo.sy, geo.x, geo.y
	if sx != 2 || sy != 2.4 || x != 0 || y != 0 {
		t.Fatalf("stretch: scale %v,%v at (%v, %v), want 2,2.4 at (0, 0)", sx, sy, x, y)
	}
	if geo := placeScene(FitCover, 0, 0, 0, 640, 360, area); geo.sx != 1 || geo.sy != 1 {
		sx, sy := geo.sx, geo.sy
		t.Fatalf("no background: scale %v,%v, want 1", sx, sy)
	}

	w, h := propSize(&Prop{}, 16, 24, 2, 2)
	if w != 32 || h != 48 {
		t.Errorf("unsized prop %vx%v, want 32x48", w, h)
	}
	w, h = propSize(&Prop{W: 10}, 16, 24, 2, 2)
	if w != 10 || h != 48 {
		t.Errorf("half-sized prop %vx%v, want 10x48", w, h)
	}
}

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, image.NewNRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
}

func validGame() (*Game, *Scene) {
	g := NewGame("t", 320, 200)
	s := &Scene{Name: "room", Layers: []SceneLayer{{Asset: &Asset{Name: "bg"}, Z: -1}}}
	g.SceneManager.Register(s)
	st := &Stage{Name: "world"}
	g.StageManager.Register(st)
	g.StartScene = s
	g.StartStage = st
	return g, s
}

func TestValidatePictures(t *testing.T) {
	dir := t.TempDir()
	strip := filepath.Join(dir, "strip.png")
	writePNG(t, strip, 96, 20)
	data := filepath.Join(dir, "strip.json")
	if err := os.WriteFile(data, []byte(`{"frames": [{"frame": {"x": 0, "y": 0, "w": 48, "h": 20}, "duration": 100}, {"frame": {"x": 48, "y": 0, "w": 48, "h": 20}, "duration": 100}], "meta": {"frameTags": [{"name": "idle", "from": 0, "to": 1}]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	small := filepath.Join(dir, "small.png")
	writePNG(t, small, 48, 20)
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte(`{"frames": `), 0o644); err != nil {
		t.Fatal(err)
	}

	g, _ := validGame()
	if err := g.Validate(); err != nil {
		t.Fatalf("valid game: %v", err)
	}

	cases := []struct {
		name string
		edit func(g *Game, s *Scene)
		want error
	}{
		{"strip that divides", func(g *Game, s *Scene) {
			s.Props = []Prop{{Name: "p", Picture: &SpriteAnimation{Sheet: &Asset{Name: "s", Path: strip}, Frames: 4, FPS: 4}}}
		}, nil},
		{"strip that does not divide", func(g *Game, s *Scene) {
			s.Props = []Prop{{Name: "p", Picture: &SpriteAnimation{Sheet: &Asset{Name: "s", Path: strip}, Frames: 5, FPS: 4}}}
		}, iwsprite.ErrStripWidth},
		{"missing sheet is not checked", func(g *Game, s *Scene) {
			s.Props = []Prop{{Name: "p", Picture: &SpriteAnimation{Sheet: &Asset{Name: "s", Path: filepath.Join(dir, "none.png")}, Frames: 5}}}
		}, nil},
		{"prop with no picture", func(g *Game, s *Scene) {
			s.Props = []Prop{{Name: "p"}}
		}, ErrBadPicture},
		{"animated background", func(g *Game, s *Scene) {
			s.Layers = []SceneLayer{{Picture: &SpriteAnimation{Sheet: &Asset{Name: "s", Path: strip}, Frames: 4}, Z: -1}}
		}, ErrBadPicture},
		{"animated foreground", func(g *Game, s *Scene) {
			s.Layers = append(s.Layers, SceneLayer{Picture: &SpriteAnimation{Sheet: &Asset{Name: "s", Path: strip}, Frames: 4}, Z: 1})
		}, nil},
		{"tag in data", func(g *Game, s *Scene) {
			g.CharacterManager.Register(&Character{Name: "c", Poses: map[Pose]Picture{
				PoseIdle: &SpriteAnimation{Sheet: &Asset{Name: "s", Path: strip}, Data: &Asset{Name: "d", Path: data}, Tag: "idle"},
			}})
		}, nil},
		{"tag missing from data", func(g *Game, s *Scene) {
			g.CharacterManager.Register(&Character{Name: "c", Poses: map[Pose]Picture{
				PoseWalk: &SpriteAnimation{Sheet: &Asset{Name: "s", Path: strip}, Data: &Asset{Name: "d", Path: data}, Tag: "walk"},
			}})
		}, iwsprite.ErrMissingTag},
		{"data that does not parse", func(g *Game, s *Scene) {
			g.ItemManager.Register(&Item{Name: "tape", Sprite: &SpriteAnimation{Sheet: &Asset{Name: "s", Path: strip}, Data: &Asset{Name: "d", Path: bad}}})
		}, ErrBadPicture},
		{"layers the size of the sheet", func(g *Game, s *Scene) {
			g.CharacterManager.Register(&Character{Name: "c", Poses: map[Pose]Picture{
				PoseIdle: &SpriteAnimation{Sheet: &Asset{Name: "s", Path: strip}, Layers: []*Asset{{Name: "l", Path: strip}, {Name: "gone", Path: filepath.Join(dir, "none.png")}}, Frames: 4, FPS: 4},
			}})
		}, nil},
		{"layer of another size", func(g *Game, s *Scene) {
			g.ItemManager.Register(&Item{Name: "tape", Sprite: &Sprite{Sheet: &Asset{Name: "s", Path: strip}, Layers: []*Asset{{Name: "l", Path: small}}}})
		}, iwsprite.ErrLayerSize},
		{"a sprite item", func(g *Game, s *Scene) {
			g.ItemManager.Register(&Item{Name: "tape", Sprite: &Sprite{Sheet: &Asset{Name: "s", Path: strip}}})
		}, nil},
	}
	for _, c := range cases {
		g, s := validGame()
		c.edit(g, s)
		err := g.Validate()
		switch {
		case c.want == nil && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.want != nil && !errors.Is(err, c.want):
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		case c.want != nil && !errors.Is(err, ErrBadPicture):
			t.Errorf("%s: %v is not ErrBadPicture", c.name, err)
		}
	}
}

func TestPictureSheetsStackTheLayers(t *testing.T) {
	dir := t.TempDir()
	body, coat, small := filepath.Join(dir, "body.png"), filepath.Join(dir, "coat.png"), filepath.Join(dir, "small.png")
	writePNG(t, body, 96, 20)
	writePNG(t, coat, 96, 20)
	writePNG(t, small, 48, 20)
	g := NewGame("t", 320, 200)
	coatAsset := &Asset{Name: "coat", Path: coat}
	p := &SpriteAnimation{
		Sheet:  &Asset{Name: "body", Path: body},
		Layers: []*Asset{nil, {Name: "gone", Path: filepath.Join(dir, "none.png")}, {Name: "small", Path: small}, coatAsset},
		Frames: 4,
	}
	img, ok := g.pictureSheet(p)
	if !ok {
		t.Fatal("sheet did not load")
	}
	sheets := g.pictureSheets(p, img)
	if len(sheets) != 2 || sheets[0] != img || sheets[1] != g.loaded.image(coatAsset) {
		t.Errorf("sheets %v, want the body then the coat", sheets)
	}
	if got := g.pictureSheets(&Sprite{Sheet: p.Sheet}, img); len(got) != 1 {
		t.Errorf("no layers: %d sheets", len(got))
	}
}
