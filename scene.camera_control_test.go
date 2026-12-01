package inkwell

import "testing"

func TestControlledCameraSteps(t *testing.T) {
	if next, _ := controlledCamera(cameraScrolling, 100, -240, 0, 1, 1280); next != 0 {
		t.Errorf("scroll left past the edge: %v, want 0", next)
	}
	if next, _ := controlledCamera(cameraScrolling, 100, 120, 0, 0.5, 1280); next != 160 {
		t.Errorf("scroll right half a second: %v, want 160", next)
	}
	if next, arrived := controlledCamera(cameraPanning, 0, 240, 1000, 1, 1280); next != 240 || arrived {
		t.Errorf("pan one second: %v %v, want 240 not arrived", next, arrived)
	}
	if next, arrived := controlledCamera(cameraPanning, 900, 240, 1000, 1, 1280); next != 1000 || !arrived {
		t.Errorf("pan the last stretch: %v %v, want 1000 arrived", next, arrived)
	}
	if next, arrived := controlledCamera(cameraPanning, 1200, 240, 5000, 1, 1280); next != 1280 || !arrived {
		t.Errorf("pan beyond the edge: %v %v, want 1280 arrived", next, arrived)
	}
	if next, _ := controlledCamera(cameraHolding, 700, 0, 0, 1, 1280); next != 700 {
		t.Errorf("hold: %v, want 700", next)
	}
}

func TestGameCameraControls(t *testing.T) {
	g, paul := scrollingGame(t, 960)
	g.CenterCamera()
	g.chars[paul.Name].pos = Point{X: 1900, Y: 200}

	g.HoldCamera()
	for i := 0; i < 120; i++ {
		g.tickCamera(1.0 / 60)
	}
	if g.CameraX() != 640 || g.CameraMoving() {
		t.Errorf("held camera at %v moving %v, want 640 still", g.CameraX(), g.CameraMoving())
	}

	g.ScrollCamera(-240)
	if !g.CameraMoving() {
		t.Error("a scroll that has room is not moving")
	}
	for i := 0; i < 600; i++ {
		g.tickCamera(1.0 / 60)
	}
	if g.CameraX() != 0 || g.CameraMoving() {
		t.Errorf("scroll left to the edge: %v moving %v, want 0 stopped", g.CameraX(), g.CameraMoving())
	}

	area := g.SceneArea()
	g.PanCamera(area.X+area.W/2+1000, 0)
	for i := 0; i < 600 && g.CameraMoving(); i++ {
		g.tickCamera(1.0 / 60)
	}
	if g.CameraX() != 1000 || g.CameraMoving() || g.cameraMode != cameraHolding {
		t.Errorf("pan to world point: camera %v moving %v mode %v, want 1000, stopped, holding", g.CameraX(), g.CameraMoving(), g.cameraMode)
	}

	g.FollowCamera()
	for i := 0; i < 600; i++ {
		g.tickCamera(1.0 / 60)
	}
	if g.CameraX() != 1280 {
		t.Errorf("follow again with the player at the right edge: %v, want 1280", g.CameraX())
	}

	g.HoldCamera()
	g.CenterCamera()
	if g.cameraMode != cameraFollowing {
		t.Error("a scene entry did not end the hold")
	}
}
