package inkwell

import "math"

// cameraEase is how fast the camera closes on its target, per second: each
// frame it covers 1 - e^(-cameraEase·dt) of the distance left, so it moves
// the same way at any frame rate and covers about 95% of a jump in half a
// second.
const cameraEase = 6.0

// cameraSnap is the distance, in screen units, under which the easing camera
// lands on its target rather than creeping closer for ever.
const cameraSnap = 0.05

// sceneGeometry is where a scene's picture lies: the scale it is drawn at,
// the corner of its background with the camera at 0, the background size
// that placement is for, the part of the screen the camera shows and how
// far the camera can scroll.
type sceneGeometry struct {
	// sx, sy are the picture scale on each axis.
	sx, sy float64
	// x, y are the background's top-left corner on screen with the camera
	// at 0, which is also where it lies in world coordinates.
	x, y float64
	// w, h are the background's size in its own pixels; 0, 0 when the
	// scene has no background image.
	w, h int
	// viewX, viewW are the left edge and the width of the screen strip the
	// scene is seen through: SceneArea under FitCover, the window under
	// FitStretch.
	viewX, viewW float64
	// maxCamera is the largest camera X: how much wider than the view the
	// picture is drawn, 0 for a scene that does not scroll.
	maxCamera float64
}

// worldWidth is the background's drawn width in screen units.
func (s sceneGeometry) worldWidth() float64 { return float64(s.w) * s.sx }

// placeScene fits a w×h background to the screen. With view 0 it is the
// usual fit: FitStretch stretches the background over the winW×winH window,
// each axis on its own; FitCover scales both axes by the one factor that
// covers area, centred on it; the camera never moves.
//
// With view above 0 the scale is reckoned as if the background were view
// pixels wide, by the same rules, so a wider background is drawn wider than
// the screen: its left edge lies at the view's left edge (centred instead
// when it is drawn narrower than the view), and maxCamera is how much of
// it is out of sight. A zero size fits at scale 1 at the corner of the
// window (FitStretch) or the area (FitCover).
func placeScene(fit SceneFit, view, w, h, winW, winH int, area Rectangle) sceneGeometry {
	g := sceneGeometry{w: w, h: h, sx: 1, sy: 1}
	if fit == FitCover {
		g.viewX, g.viewW = area.X, area.W
		g.x, g.y = area.X, area.Y
	} else {
		g.viewW = float64(winW)
	}
	if w <= 0 || h <= 0 {
		g.w, g.h = 0, 0
		return g
	}
	if view <= 0 {
		if fit == FitCover {
			scale, x, y := coverPlacement(w, h, area)
			g.sx, g.sy, g.x, g.y = scale, scale, x, y
			return g
		}
		g.sx, g.sy = float64(winW)/float64(w), float64(winH)/float64(h)
		return g
	}
	if fit == FitCover {
		scale := math.Max(area.W/float64(view), area.H/float64(h))
		g.sx, g.sy = scale, scale
		g.y = area.Y + (area.H-float64(h)*scale)/2
	} else {
		g.sx, g.sy = float64(winW)/float64(view), float64(winH)/float64(h)
	}
	if extra := g.worldWidth() - g.viewW; extra > 0 {
		g.maxCamera = extra
	} else {
		g.x = g.viewX - extra/2
	}
	return g
}

// worldRect is area widened to the right by the camera's reach: the
// rectangle of the whole scene in world coordinates, which is what an Exit
// with no Area of its own sits on the edge of.
func worldRect(area Rectangle, maxCamera float64) Rectangle {
	area.W += maxCamera
	return area
}

// cameraFollow moves a camera target just enough to bring a player at world
// X px back into the middle third of the view, viewW wide from viewX, and
// keeps it within [0, maxCamera]. A player already inside the band leaves
// the target where it is.
func cameraFollow(target, px, viewX, viewW, maxCamera float64) float64 {
	lo := viewX + target + viewW/3
	hi := viewX + target + viewW*2/3
	switch {
	case px < lo:
		target -= lo - px
	case px > hi:
		target += px - hi
	}
	return clampFloat(target, 0, maxCamera)
}

// cameraEaseStep moves the camera from cam towards target over dt seconds
// by exponential smoothing at cameraEase per second, landing on the target
// once it is within cameraSnap.
func cameraEaseStep(cam, target, dt float64) float64 {
	cam += (target - cam) * (1 - math.Exp(-cameraEase*dt))
	if math.Abs(target-cam) < cameraSnap {
		return target
	}
	return cam
}

// cameraCentre is the camera X that shows the middle of a scene.
func cameraCentre(maxCamera float64) float64 { return maxCamera / 2 }

func clampFloat(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

// sceneGeometry is the placement of scene s's picture under the game's
// SceneFit and SceneView. With SceneView set, a background that is only a
// placeholder counts as SceneView pixels wide, so missing art never
// scrolls.
func (g *Game) sceneGeometry(s *Scene) sceneGeometry {
	return g.layersGeometry(sortedLayers(s))
}

// layersGeometry is sceneGeometry for a scene's layers already sorted back
// to front.
func (g *Game) layersGeometry(layers []SceneLayer) sceneGeometry {
	w, h := backgroundSize(g, layers)
	if g.SceneView > 0 && w > 0 && g.loaded.isPlaceholder(layers[0].Asset) {
		w = g.SceneView
	}
	return placeScene(g.SceneFit, g.SceneView, w, h, g.Width, g.Height, g.SceneArea())
}

// sceneWorldRect is the rectangle of scene s in world coordinates:
// SceneArea, widened to the scene's full drawn width when it scrolls. With
// SceneView 0 it is SceneArea, and no picture is loaded to find out.
func (g *Game) sceneWorldRect(s *Scene) Rectangle {
	if g.SceneView <= 0 {
		return g.SceneArea()
	}
	return worldRect(g.SceneArea(), g.sceneGeometry(s).maxCamera)
}

// currentGeometry is the current scene's geometry, and false when the game
// is in no scene or SceneView is off, where the camera stays at 0.
func (g *Game) currentGeometry() (sceneGeometry, bool) {
	if g.SceneView <= 0 || g.currentScene == "" {
		return sceneGeometry{}, false
	}
	s, ok := g.SceneManager.Get(g.currentScene)
	if !ok {
		return sceneGeometry{}, false
	}
	return g.sceneGeometry(s), true
}

// CameraX is how far, in screen units, the current scene is scrolled to the
// right: the world X of the left edge of what the screen shows, less the
// left edge of the view. It is 0 with SceneView off and in every scene whose
// picture is not wider than the screen shows; see [Game.SceneView].
// Subtract it from a world X to draw there, as [Game.WorldToScreen] does.
func (g *Game) CameraX() float64 { return g.cameraX }

// CenterCamera puts the camera on the middle of the current scene at once,
// with no easing, which is where a scene is first seen. The player is
// followed again from the next frame, ending any hold, scroll or pan. It does nothing to a scene that does
// not scroll but keep the camera at 0.
func (g *Game) CenterCamera() {
	g.cameraMode = cameraFollowing
	geo, ok := g.currentGeometry()
	if !ok {
		g.cameraX, g.cameraTarget = 0, 0
		return
	}
	g.cameraX = cameraCentre(geo.maxCamera)
	g.cameraTarget = g.cameraX
}

// SnapCamera puts the camera where following the player would bring it, at
// once and with no easing: centred on the scene, then moved just enough to
// put Player inside the middle third of the view. A game that moves the
// player far in one step — a teleport, a cut — calls it to skip the slide;
// a loaded save gets it on its own. With no player shown in the scene it
// is CenterCamera.
func (g *Game) SnapCamera() {
	g.CenterCamera()
	geo, ok := g.currentGeometry()
	if !ok {
		return
	}
	g.cameraTarget = g.followTarget(geo)
	g.cameraX = g.cameraTarget
}

// followTarget is the camera target that keeps the player in the dead zone,
// or the target as it stands when there is no player in the scene.
func (g *Game) followTarget(geo sceneGeometry) float64 {
	if g.Player == nil {
		return g.cameraTarget
	}
	c, ok := g.shownChar(g.Player.Name)
	if !ok {
		return g.cameraTarget
	}
	return cameraFollow(g.cameraTarget, c.pos.X, geo.viewX, geo.viewW, geo.maxCamera)
}

// tickCamera follows the player for one frame of dt seconds: the target
// moves to keep the player in the middle third of the view, and the camera
// eases towards it, both kept within the scene.
func (g *Game) tickCamera(dt float64) {
	geo, ok := g.currentGeometry()
	if !ok || geo.maxCamera <= 0 {
		g.cameraX, g.cameraTarget = 0, 0
		return
	}
	if g.cameraMode != cameraFollowing {
		g.tickControlledCamera(geo, dt)
		return
	}
	g.cameraTarget = g.followTarget(geo)
	g.cameraX = clampFloat(cameraEaseStep(g.cameraX, g.cameraTarget, dt), 0, geo.maxCamera)
}

// ScreenToWorld turns a point on screen, such as the mouse, into the
// current scene's world coordinates by adding [Game.CameraX] to its X.
// Hotspot areas, walkboxes and character positions are in world
// coordinates.
func (g *Game) ScreenToWorld(p Point) Point {
	p.X += g.cameraX
	return p
}

// WorldToScreen turns a point in the current scene's world coordinates into
// the place on screen it is drawn at, by subtracting [Game.CameraX] from its
// X.
func (g *Game) WorldToScreen(p Point) Point {
	p.X -= g.cameraX
	return p
}
