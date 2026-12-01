package inkwell

// cameraMode is what moves the camera of a scrolling scene: following the
// player (the zero value), holding still, scrolling at a speed, or panning
// to a point.
type cameraMode int

const (
	cameraFollowing cameraMode = iota
	cameraHolding
	cameraScrolling
	cameraPanning
)

// DefaultCameraSpeed is the speed, in screen units per second, a camera
// scroll or pan given no speed of its own moves at.
const DefaultCameraSpeed = 240.0

// ScrollCamera starts moving the camera of a scrolling scene at speed
// screen units per second, to the right for a positive speed and to the
// left for a negative one, until it reaches the picture's edge or another
// camera call changes it; the player is not followed meanwhile. A speed of
// 0 is [Game.HoldCamera]. It does nothing visible in a scene that does not
// scroll.
func (g *Game) ScrollCamera(speed float64) {
	if speed == 0 {
		g.HoldCamera()
		return
	}
	g.cameraMode, g.cameraSpeed = cameraScrolling, speed
}

// HoldCamera stops the camera where it is and stops following the player
// until [Game.FollowCamera], [Game.ScrollCamera] or [Game.PanCamera] moves
// it again, or the scene changes.
func (g *Game) HoldCamera() {
	g.cameraMode = cameraHolding
	g.cameraTarget = g.cameraX
}

// PanCamera moves the camera at speed screen units per second (0 or less is
// [DefaultCameraSpeed]) until the world point x is in the middle of the
// view, or the picture's edge stops it, and then holds it there; the player
// is not followed meanwhile. [Game.CameraMoving] reports false once it has
// arrived.
func (g *Game) PanCamera(x, speed float64) {
	if speed <= 0 {
		speed = DefaultCameraSpeed
	}
	g.cameraMode, g.cameraSpeed, g.cameraPanX = cameraPanning, speed, x
}

// FollowCamera makes the camera follow the player again, keeping it in the
// middle third of the view, which is what a scene starts with.
func (g *Game) FollowCamera() {
	g.cameraMode = cameraFollowing
}

// CameraMoving tells whether a [Game.ScrollCamera] or [Game.PanCamera] is
// still moving the camera: false once a pan has arrived or a scroll has
// reached the picture's edge, while following or holding, and in a scene
// that does not scroll.
func (g *Game) CameraMoving() bool {
	geo, ok := g.currentGeometry()
	if !ok || geo.maxCamera <= 0 {
		return false
	}
	switch g.cameraMode {
	case cameraPanning:
		return true
	case cameraScrolling:
		return !(g.cameraSpeed < 0 && g.cameraX <= 0) && !(g.cameraSpeed > 0 && g.cameraX >= geo.maxCamera)
	}
	return false
}

// controlledCamera is the camera X after dt seconds under a hold, a scroll
// or a pan, and whether a pan has arrived.
func controlledCamera(mode cameraMode, cam, speed, panTo, dt, maxCamera float64) (next float64, arrived bool) {
	switch mode {
	case cameraScrolling:
		return clampFloat(cam+speed*dt, 0, maxCamera), false
	case cameraPanning:
		target := clampFloat(panTo, 0, maxCamera)
		step := speed * dt
		if d := target - cam; d > step {
			return cam + step, false
		} else if d < -step {
			return cam - step, false
		}
		return target, true
	}
	return clampFloat(cam, 0, maxCamera), false
}

// panCameraX is the camera X that puts world point x in the middle of the
// view.
func panCameraX(x float64, geo sceneGeometry) float64 {
	return x - geo.viewX - geo.viewW/2
}

// tickControlledCamera moves the camera one frame under a hold, a scroll or
// a pan, and turns an arrived pan into a hold.
func (g *Game) tickControlledCamera(geo sceneGeometry, dt float64) {
	next, arrived := controlledCamera(g.cameraMode, g.cameraX, g.cameraSpeed, panCameraX(g.cameraPanX, geo), dt, geo.maxCamera)
	g.cameraX, g.cameraTarget = next, next
	if arrived {
		g.cameraMode = cameraHolding
	}
}
