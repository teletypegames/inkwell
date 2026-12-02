package inkwell

import (
	"errors"
	"math"
	"path/filepath"
	"testing"
)

var realworldArea = Rectangle{X: 0, Y: 20, W: 640, H: 242}

func TestPlaceSceneWithSceneView(t *testing.T) {
	cases := []struct {
		name      string
		view, w   int
		sx, x     float64
		worldW    float64
		maxCamera float64
	}{
		{"off: today's cover", 0, 960, 242.0 / 150, (640 - 960*242.0/150) / 2, 960 * 242.0 / 150, 0},
		{"view-wide background", 320, 320, 2, 0, 640, 0},
		{"three views wide", 320, 960, 2, 0, 1920, 1280},
		{"narrower than the view is centred", 320, 200, 2, 120, 400, 0},
	}
	for _, c := range cases {
		geo := placeScene(FitCover, c.view, c.w, 150, 640, 360, realworldArea)
		if geo.sx != c.sx || geo.sy != c.sx || geo.x != c.x || geo.worldWidth() != c.worldW || geo.maxCamera != c.maxCamera {
			t.Errorf("%s: scale %v,%v x %v world %v max %v; want %v x %v world %v max %v",
				c.name, geo.sx, geo.sy, geo.x, geo.worldWidth(), geo.maxCamera, c.sx, c.x, c.worldW, c.maxCamera)
		}
		if geo.y != 20-29 && c.view > 0 {
			t.Errorf("%s: y %v, want -9", c.name, geo.y)
		}
		if geo.viewX != 0 || geo.viewW != 640 {
			t.Errorf("%s: view %v+%v, want 0+640", c.name, geo.viewX, geo.viewW)
		}
	}

	geo := placeScene(FitStretch, 320, 960, 150, 640, 360, realworldArea)
	if geo.sx != 2 || geo.sy != 2.4 || geo.x != 0 || geo.maxCamera != 1280 || geo.viewW != 640 {
		t.Errorf("stretch: %+v", geo)
	}
}

func TestCameraFollowDeadZone(t *testing.T) {
	const viewX, viewW, maxCam = 0.0, 640.0, 1280.0
	if got := cameraFollow(640, 640+320, viewX, viewW, maxCam); got != 640 {
		t.Errorf("player in the middle: target %v, want 640", got)
	}
	if got := cameraFollow(640, 640+213.4, viewX, viewW, maxCam); got != 640 {
		t.Errorf("player just inside the band: target %v, want 640", got)
	}
	if got := cameraFollow(640, 640+500, viewX, viewW, maxCam); math.Abs(got-(640+500-viewW*2/3)) > 1e-9 {
		t.Errorf("player right of the band: target %v, want %v", got, 640+500-viewW*2/3)
	}
	if got := cameraFollow(640, 640+100, viewX, viewW, maxCam); math.Abs(got-(640+100-viewW/3)) > 1e-9 {
		t.Errorf("player left of the band: target %v, want %v", got, 640+100-viewW/3)
	}
	if got := cameraFollow(640, 10, viewX, viewW, maxCam); got != 0 {
		t.Errorf("player at the left edge: target %v, want 0", got)
	}
	if got := cameraFollow(640, 1910, viewX, viewW, maxCam); got != maxCam {
		t.Errorf("player at the right edge: target %v, want %v", got, maxCam)
	}
	if got := cameraFollow(0, 600, 0, 640, 0); got != 0 {
		t.Errorf("scene that does not scroll: target %v, want 0", got)
	}
}

func TestCameraEaseConverges(t *testing.T) {
	cam, target := 640.0, 0.0
	prev := math.Abs(target - cam)
	for i := 0; i < 30; i++ {
		cam = cameraEaseStep(cam, target, 1.0/60)
		d := math.Abs(target - cam)
		if d >= prev {
			t.Fatalf("frame %d: distance %v did not shrink from %v", i, d, prev)
		}
		prev = d
	}
	half := 640.0
	for i := 0; i < 30; i++ {
		half = cameraEaseStep(half, 0, 1.0/60)
	}
	if want := 640 * math.Exp(-cameraEase*0.5); math.Abs(half-want) > 1e-6 {
		t.Errorf("after half a second at 60 fps: %v, want %v", half, want)
	}
	once := cameraEaseStep(640, 0, 0.5)
	if math.Abs(once-half) > 1e-6 {
		t.Errorf("one half-second step %v, thirty frames %v: not frame-rate independent", once, half)
	}
	for i := 0; i < 600; i++ {
		cam = cameraEaseStep(cam, target, 1.0/60)
	}
	if cam != target {
		t.Errorf("after ten seconds the camera is at %v, want it on %v", cam, target)
	}
}

func scrollingGame(t *testing.T, bgW int) (*Game, *Character) {
	t.Helper()
	bg := filepath.Join(t.TempDir(), "bg.png")
	writePNG(t, bg, bgW, 150)
	g := NewGame("t", 640, 360)
	g.SceneFit = FitCover
	g.SceneRect = realworldArea
	g.SceneView = 320
	paul := &Character{Name: "paul"}
	g.CharacterManager.Register(paul)
	g.Player = paul
	s := &Scene{Name: "street", Layers: []SceneLayer{{Asset: &Asset{Name: "bg", Path: bg}, Z: -1}}}
	g.SceneManager.Register(s)
	g.currentScene = "street"
	g.placeActors("street")
	return g, paul
}

func TestCameraFollowsThePlayer(t *testing.T) {
	g, paul := scrollingGame(t, 960)
	g.CenterCamera()
	if g.CameraX() != 640 {
		t.Fatalf("centred camera at %v, want 640", g.CameraX())
	}
	g.chars[paul.Name].pos = Point{X: 640 + 320, Y: 200}
	g.tickCamera(1.0 / 60)
	if g.CameraX() != 640 {
		t.Errorf("player in the band moved the camera to %v", g.CameraX())
	}
	g.chars[paul.Name].pos = Point{X: 1900, Y: 200}
	for i := 0; i < 600; i++ {
		g.tickCamera(1.0 / 60)
	}
	if g.CameraX() != 1280 {
		t.Errorf("player at the right edge: camera %v, want 1280", g.CameraX())
	}
	g.chars[paul.Name].pos = Point{X: 5, Y: 200}
	g.SnapCamera()
	if g.CameraX() != 0 {
		t.Errorf("snap with the player at the left edge: camera %v, want 0", g.CameraX())
	}
	if got := g.ScreenToWorld(Point{X: 100, Y: 50}); got != (Point{X: 100, Y: 50}) {
		t.Errorf("screen to world at camera 0: %v", got)
	}

	g.Player = nil
	g.CenterCamera()
	g.tickCamera(1.0 / 60)
	if g.CameraX() != 640 {
		t.Errorf("no player: camera %v, want it to stay centred at 640", g.CameraX())
	}
}

func TestNarrowSceneKeepsTheCameraAtZero(t *testing.T) {
	g, paul := scrollingGame(t, 320)
	g.CenterCamera()
	g.chars[paul.Name].pos = Point{X: 630, Y: 200}
	g.tickCamera(1.0 / 60)
	if g.CameraX() != 0 {
		t.Errorf("camera %v in a scene the screen's width", g.CameraX())
	}
	g.SceneView = 0
	g.SnapCamera()
	if g.CameraX() != 0 {
		t.Errorf("camera %v with SceneView off", g.CameraX())
	}
}

func TestScreenWorldConversionForHitTests(t *testing.T) {
	g := NewGame("t", 640, 360)
	s := &Scene{Name: "street", Hotspots: []Hotspot{{Name: "door", Area: Rect(1000, 100, 50, 50)}}}
	g.SceneManager.Register(s)
	g.currentScene = "street"
	g.cameraX = 900
	if got := g.ScreenToWorld(Point{X: 120, Y: 120}); got != (Point{X: 1020, Y: 120}) {
		t.Errorf("screen to world %v, want (1020, 120)", got)
	}
	if got := g.WorldToScreen(Point{X: 1020, Y: 120}); got != (Point{X: 120, Y: 120}) {
		t.Errorf("world to screen %v, want (120, 120)", got)
	}
	if h := g.HotspotAt(Point{X: 120, Y: 120}); h == nil || h.Name != "door" {
		t.Errorf("hotspot under the scrolled pointer: %v, want door", h)
	}
	if h := g.HotspotAt(Point{X: 1020, Y: 120}); h != nil {
		t.Errorf("unscrolled point hit %q", h.Name)
	}
}

func TestExitStripsSitOnTheWorldEdges(t *testing.T) {
	g := NewGame("t", 640, 360)
	world := worldRect(realworldArea, 1280)
	if world != (Rectangle{X: 0, Y: 20, W: 1920, H: 242}) {
		t.Fatalf("world rect %v", world)
	}
	left := Exit{Side: ExitLeft}.hotspot(g, world).Area.Bounds()
	right := Exit{Side: ExitRight}.hotspot(g, world).Area.Bounds()
	if left.X != 0 {
		t.Errorf("left exit at %v, want 0", left.X)
	}
	if right.X+right.W != 1920 {
		t.Errorf("right exit ends at %v, want 1920", right.X+right.W)
	}
	if right.Y != left.Y || left.Y <= 20 {
		t.Errorf("exits at y %v and %v", left.Y, right.Y)
	}
	if got := g.sceneWorldRect(&Scene{Name: "x"}); got != g.SceneArea() {
		t.Errorf("SceneView off: world rect %v, want the scene area", got)
	}
}

func TestValidateSceneWidth(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		w     int
		view  int
		limit int
		want  error
	}{
		{960, 320, 960, nil},
		{961, 320, 960, ErrBadPicture},
		{2000, 320, 0, nil},
		{5000, 0, 0, nil},
		{700, 0, 600, ErrBadPicture},
	} {
		bg := filepath.Join(dir, "bg.png")
		writePNG(t, bg, c.w, 150)
		g, s := validGame()
		g.SceneView = c.view
		g.MaxSceneWidth = c.limit
		s.Layers = []SceneLayer{{Asset: &Asset{Name: "bg", Path: bg}, Z: -1}}
		err := g.Validate()
		if c.want == nil && err != nil || c.want != nil && !errors.Is(err, c.want) {
			t.Errorf("%d px under SceneView %d, MaxSceneWidth %d: %v, want %v", c.w, c.view, c.limit, err, c.want)
		}
	}
	for _, edit := range []func(g *Game){
		func(g *Game) { g.SceneView = -1 },
		func(g *Game) { g.MaxSceneWidth = -1 },
	} {
		g, _ := validGame()
		edit(g)
		if err := g.Validate(); !errors.Is(err, ErrBadPicture) {
			t.Errorf("negative setting: %v", err)
		}
	}
}
