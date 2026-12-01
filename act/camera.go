package act

import "git.teletypegames.org/engines/inkwell/inkbase"

type cameraAction struct {
	call func(CameraHost)
	wait bool
}

// CameraScroll starts the camera of a scrolling scene moving at speed screen
// units per second (negative is to the left) until the picture's edge or
// the next camera action; the script goes on at once.
func CameraScroll(speed float64) inkbase.Action {
	return &cameraAction{call: func(h CameraHost) { h.ScrollCamera(speed) }}
}

// CameraHold stops the camera where it is and stops it following the
// player; the script goes on at once.
func CameraHold() inkbase.Action {
	return &cameraAction{call: func(h CameraHost) { h.HoldCamera() }}
}

// CameraPanTo moves the camera at speed screen units per second (0 is the
// engine's default) until world point x is in the middle of the view, and
// holds the script until it arrives; the camera then holds there.
func CameraPanTo(x, speed float64) inkbase.Action {
	return &cameraAction{call: func(h CameraHost) { h.PanCamera(x, speed) }, wait: true}
}

// CameraFollow makes the camera follow the player again; the script goes
// on at once.
func CameraFollow() inkbase.Action {
	return &cameraAction{call: func(h CameraHost) { h.FollowCamera() }}
}

func (a *cameraAction) Start() inkbase.Runner { return &cameraRunner{spec: a} }

type cameraRunner struct {
	spec    *cameraAction
	started bool
}

func (r *cameraRunner) Tick(ctx *inkbase.Ctx) inkbase.Status {
	host := ctx.Game.(CameraHost)
	if !r.started {
		r.started = true
		r.spec.call(host)
	}
	if r.spec.wait && host.CameraMoving() {
		return inkbase.StatusRunning
	}
	return inkbase.StatusDone
}
