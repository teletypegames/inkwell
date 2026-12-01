package sprite

import (
	"errors"
	"image"
	"os"
	"reflect"
	"testing"

	"git.teletypegames.org/engines/inkwell/inkbase"
)

func TestStripRects(t *testing.T) {
	b := image.Rect(0, 0, 96, 40)
	still := &SpriteAnimation{}
	if got := still.rectIn(b, 0); got != b {
		t.Errorf("Frames 0: %v, want whole sheet", got)
	}
	one := &SpriteAnimation{Frames: 1}
	if got := one.rectIn(b, 0); got != b {
		t.Errorf("Frames 1: %v, want whole sheet", got)
	}
	four := &SpriteAnimation{Frames: 4}
	want := []image.Rectangle{
		image.Rect(0, 0, 24, 40), image.Rect(24, 0, 48, 40),
		image.Rect(48, 0, 72, 40), image.Rect(72, 0, 96, 40),
	}
	for i, w := range want {
		if got := four.rectIn(b, i); got != w {
			t.Errorf("Frames 4, frame %d: %v, want %v", i, got, w)
		}
	}
	if got := four.rectIn(b, 9); got != b {
		t.Errorf("frame out of range: %v, want whole sheet", got)
	}
}

func TestCheckStripWidthAndTag(t *testing.T) {
	if err := (&SpriteAnimation{Frames: 4}).Check(96); err != nil {
		t.Errorf("96/4: %v", err)
	}
	if err := (&SpriteAnimation{Frames: 5}).Check(96); !errors.Is(err, ErrStripWidth) {
		t.Errorf("96/5: %v, want ErrStripWidth", err)
	}
	if err := (&SpriteAnimation{Frames: 5}).Check(0); err != nil {
		t.Errorf("unknown width: %v", err)
	}
	if err := (&SpriteAnimation{Tag: "walk"}).Check(96); !errors.Is(err, ErrMissingTag) {
		t.Errorf("tag without data: %v, want ErrMissingTag", err)
	}
	a := &SpriteAnimation{Data: &inkbase.Asset{Name: "d"}, Tag: "walk"}
	if err := a.Check(96); err != nil {
		t.Errorf("unbound data: %v", err)
	}
	a.Bind(&SheetData{Frames: []Frame{{}}, Tags: map[string]Tag{"idle": {}}})
	if err := a.Check(96); !errors.Is(err, ErrMissingTag) {
		t.Errorf("missing tag: %v, want ErrMissingTag", err)
	}
	a.Tag = "idle"
	if err := a.Check(97); err != nil {
		t.Errorf("tag present: %v (width is not checked with data)", err)
	}
}

func frames(a *SpriteAnimation, times ...float64) []int {
	out := make([]int, len(times))
	for i, t := range times {
		out[i] = a.FrameAt(t)
	}
	return out
}

func TestFrameAtWithFPS(t *testing.T) {
	ts := []float64{0, 0.3, 0.5, 1.0, 1.5, 2.0, 2.6, 3.1, 10}
	cases := []struct {
		mode Playback
		want []int
	}{
		{PlayLoop, []int{0, 0, 1, 2, 0, 1, 2, 0, 2}},
		{PlayOnce, []int{0, 0, 1, 2, 2, 2, 2, 2, 2}},
		{PlayPingPong, []int{0, 0, 1, 2, 1, 0, 1, 2, 0}},
	}
	for _, c := range cases {
		a := &SpriteAnimation{Frames: 3, FPS: 2, Mode: c.mode}
		if got := frames(a, ts...); !reflect.DeepEqual(got, c.want) {
			t.Errorf("mode %d: %v, want %v", c.mode, got, c.want)
		}
	}
	if got := (&SpriteAnimation{Frames: 3}).FrameAt(5); got != 0 {
		t.Errorf("FPS 0: frame %d, want 0", got)
	}
	if d := (&SpriteAnimation{Frames: 4, FPS: 8}).Duration(); d != 0.5 {
		t.Errorf("Duration %v, want 0.5", d)
	}
	if d := (&SpriteAnimation{Frames: 1, FPS: 8}).Duration(); d != 0 {
		t.Errorf("still Duration %v, want 0", d)
	}
}

func sheet(durations ...float64) *SheetData {
	d := &SheetData{Tags: map[string]Tag{}}
	for i, s := range durations {
		d.Frames = append(d.Frames, Frame{Rect: inkbase.Rectangle{X: float64(i * 10), W: 10, H: 10}, Duration: s})
	}
	return d
}

func TestFrameAtWithDurations(t *testing.T) {
	a := &SpriteAnimation{Data: &inkbase.Asset{Name: "d"}, Frames: 99, FPS: 99}
	a.Bind(sheet(0.1, 0.3, 0.1))
	if got := frames(a, 0, 0.05, 0.1, 0.39, 0.4, 0.45, 0.5, 0.55); !reflect.DeepEqual(got, []int{0, 0, 1, 1, 2, 2, 0, 0}) {
		t.Errorf("loop: %v", got)
	}
	if d := a.Duration(); d < 0.4999 || d > 0.5001 {
		t.Errorf("Duration %v, want 0.5", d)
	}
	if n := a.FrameCount(); n != 3 {
		t.Errorf("FrameCount %d, want 3 (Frames ignored)", n)
	}
	a.Mode = PlayOnce
	if got := a.FrameAt(7); got != 2 {
		t.Errorf("once after the end: %d, want 2", got)
	}
	a.Mode = PlayPingPong
	if got := frames(a, 0.55, 0.75, 0.81, 0.85); !reflect.DeepEqual(got, []int{1, 1, 0, 0}) {
		t.Errorf("pingpong back: %v", got)
	}
}

func TestTagRangesAndDirections(t *testing.T) {
	d := sheet(1, 1, 1, 1, 1, 1)
	d.Tags["idle"] = Tag{From: 0, To: 1, Direction: DirForward}
	d.Tags["walk"] = Tag{From: 2, To: 5, Direction: DirForward}
	d.Tags["back"] = Tag{From: 2, To: 4, Direction: DirReverse}
	d.Tags["bob"] = Tag{From: 2, To: 4, Direction: DirPingPong}
	d.Tags["bobr"] = Tag{From: 2, To: 4, Direction: DirPingPongReverse}
	ts := []float64{0, 1, 2, 3, 4, 5}
	cases := []struct {
		tag   string
		count int
		want  []int
	}{
		{"idle", 2, []int{0, 1, 0, 1, 0, 1}},
		{"walk", 4, []int{2, 3, 4, 5, 2, 3}},
		{"back", 3, []int{4, 3, 2, 4, 3, 2}},
		{"bob", 3, []int{2, 3, 4, 3, 2, 3}},
		{"bobr", 3, []int{4, 3, 2, 3, 4, 3}},
	}
	for _, c := range cases {
		a := &SpriteAnimation{Data: &inkbase.Asset{Name: "d"}, Tag: c.tag}
		a.Bind(d)
		if n := a.FrameCount(); n != c.count {
			t.Errorf("%s: FrameCount %d, want %d", c.tag, n, c.count)
		}
		if got := frames(a, ts...); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", c.tag, got, c.want)
		}
	}
	a := &SpriteAnimation{Data: &inkbase.Asset{Name: "d"}, Tag: "walk", Mode: PlayOnce}
	a.Bind(d)
	if got := a.FrameAt(100); got != 5 {
		t.Errorf("once on a tag: %d, want 5", got)
	}
	if got := a.rectIn(image.Rect(0, 0, 60, 10), 3); got != image.Rect(30, 0, 40, 10) {
		t.Errorf("data rect: %v", got)
	}
}

func TestParseAsepriteObjectKeepsFileOrder(t *testing.T) {
	data := []byte(`{"frames": {
		"z.ase": {"frame": {"x": 0, "y": 0, "w": 8, "h": 9}, "duration": 100},
		"a.ase": {"frame": {"x": 8, "y": 0, "w": 8, "h": 9}, "duration": 250},
		"m.ase": {"frame": {"x": 16, "y": 0, "w": 8, "h": 9}, "duration": 50}
	}, "meta": {"frameTags": [
		{"name": "walk", "from": 0, "to": 2, "direction": "pingpong"},
		{"name": "stand", "from": 1, "to": 1}
	]}}`)
	got, err := ParseAseprite(data)
	if err != nil {
		t.Fatal(err)
	}
	want := SheetData{
		Frames: []Frame{
			{Rect: inkbase.Rectangle{X: 0, W: 8, H: 9}, Duration: 0.1},
			{Rect: inkbase.Rectangle{X: 8, W: 8, H: 9}, Duration: 0.25},
			{Rect: inkbase.Rectangle{X: 16, W: 8, H: 9}, Duration: 0.05},
		},
		Tags: map[string]Tag{
			"walk":  {From: 0, To: 2, Direction: DirPingPong},
			"stand": {From: 1, To: 1, Direction: DirForward},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestParseAsepriteArray(t *testing.T) {
	data := []byte(`{"frames": [
		{"filename": "0", "frame": {"x": 0, "y": 0, "w": 4, "h": 4}, "duration": 40},
		{"filename": "1", "frame": {"x": 4, "y": 0, "w": 4, "h": 4}, "duration": 60}
	], "meta": {"frameTags": [{"name": "x", "from": 0, "to": 1, "direction": "reverse"}]}}`)
	got, err := ParseAseprite(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Frames) != 2 || got.Frames[1].Rect.X != 4 || got.Frames[1].Duration != 0.06 {
		t.Fatalf("frames %+v", got.Frames)
	}
	if got.Tags["x"] != (Tag{From: 0, To: 1, Direction: DirReverse}) {
		t.Fatalf("tags %+v", got.Tags)
	}
}

func TestParseAsepriteErrors(t *testing.T) {
	bad := map[string]string{
		"not json":      `{`,
		"no frames":     `{"frames": {}}`,
		"frames string": `{"frames": "x"}`,
		"tag past end":  `{"frames": [{"frame": {"w": 1, "h": 1}}], "meta": {"frameTags": [{"name": "t", "from": 0, "to": 1}]}}`,
		"bad direction": `{"frames": [{"frame": {"w": 1, "h": 1}}], "meta": {"frameTags": [{"name": "t", "from": 0, "to": 0, "direction": "sideways"}]}}`,
	}
	for name, data := range bad {
		if _, err := ParseAseprite([]byte(data)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestParseAsepriteFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/aircraft.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseAseprite(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Frames) != 1 || got.Frames[0] != (Frame{Rect: inkbase.Rectangle{W: 150, H: 85}, Duration: 0.1}) || len(got.Tags) != 0 {
		t.Fatalf("got %+v", got)
	}
	a := &SpriteAnimation{Data: &inkbase.Asset{Name: "aircraft"}}
	a.Bind(&got)
	if a.FrameCount() != 1 || a.FrameAt(3) != 0 || a.Duration() != 0 {
		t.Fatalf("one-frame data: count %d frame %d duration %v", a.FrameCount(), a.FrameAt(3), a.Duration())
	}
}

func TestSpriteIsAPicture(t *testing.T) {
	s := &Sprite{Sheet: &inkbase.Asset{Name: "s"}, Frames: make([]inkbase.Rectangle, 4), FrameTime: 0.25, Faces: FacingLeft}
	var p Picture = s
	if p.SheetAsset() != s.Sheet || p.ArtFacing() != FacingLeft || p.Duration() != 1 {
		t.Fatalf("sheet %v facing %v duration %v", p.SheetAsset(), p.ArtFacing(), p.Duration())
	}
	var none *Sprite
	if none.SheetAsset() != nil || none.FrameCount() != 0 {
		t.Fatal("nil sprite")
	}
}

func TestCheckLayers(t *testing.T) {
	sheet := image.Pt(96, 20)
	if err := CheckLayers(sheet, []image.Point{{96, 20}, {}, {96, 20}}); err != nil {
		t.Errorf("same size and an unread layer: %v", err)
	}
	if err := CheckLayers(sheet, []image.Point{{96, 20}, {96, 21}}); !errors.Is(err, ErrLayerSize) {
		t.Errorf("taller layer: %v, want ErrLayerSize", err)
	}
	if err := CheckLayers(image.Point{}, []image.Point{{1, 1}}); err != nil {
		t.Errorf("unread sheet: %v", err)
	}
}

func TestLayerAssets(t *testing.T) {
	l := []*inkbase.Asset{{Name: "eyes"}}
	var pics = []Picture{&Sprite{Layers: l}, &SpriteAnimation{Layers: l}}
	for _, p := range pics {
		if got := p.LayerAssets(); len(got) != 1 || got[0].Name != "eyes" {
			t.Errorf("%T layers %v", p, got)
		}
	}
	if (*Sprite)(nil).LayerAssets() != nil || (*SpriteAnimation)(nil).LayerAssets() != nil {
		t.Error("nil pictures have layers")
	}
}
