package inkwell

import "testing"

func TestCoverPlacementFillsTheAreaAndCentres(t *testing.T) {
	cases := []struct {
		name        string
		w, h        int
		area        Rectangle
		scale, x, y float64
	}{
		{"wider area cuts top and bottom", 320, 150, Rectangle{X: 0, Y: 20, W: 640, H: 242}, 2, 0, 20 - 29},
		{"taller area cuts the sides", 100, 100, Rectangle{X: 10, Y: 0, W: 200, H: 400}, 4, 10 - 100, 0},
		{"same shape fits exactly", 320, 190, Rectangle{W: 640, H: 380}, 2, 0, 0},
	}
	for _, c := range cases {
		scale, x, y := coverPlacement(c.w, c.h, c.area)
		if scale != c.scale || x != c.x || y != c.y {
			t.Errorf("%s: got scale %v at (%v, %v), want %v at (%v, %v)", c.name, scale, x, y, c.scale, c.x, c.y)
		}
	}
}
