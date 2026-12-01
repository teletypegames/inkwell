package sprite

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"git.teletypegames.org/engines/inkwell/inkbase"
)

// SheetData is what an Aseprite JSON sheet file says about the sheet beside
// it: the frames, in file order, and the named frame ranges.
type SheetData struct {
	// Frames are the sheet's frames in the order the file lists them.
	Frames []Frame
	// Tags are the file's frameTags by name.
	Tags map[string]Tag
}

// Frame is one frame of a [SheetData]: its rectangle on the sheet and how
// long it shows, in seconds.
type Frame struct {
	Rect     inkbase.Rectangle
	Duration float64
}

// Tag is a named range of frames in a [SheetData], From to To inclusive,
// and the Direction it plays in: [DirForward], [DirReverse], [DirPingPong]
// or [DirPingPongReverse].
type Tag struct {
	From, To  int
	Direction string
}

// The directions a [Tag] plays in, as Aseprite writes them.
const (
	DirForward         = "forward"          // From to To
	DirReverse         = "reverse"          // To to From
	DirPingPong        = "pingpong"         // From to To and back, the ends shown once
	DirPingPongReverse = "pingpong_reverse" // To to From and back, the ends shown once
)

type asepriteFrame struct {
	Frame struct {
		X, Y, W, H float64
	} `json:"frame"`
	Duration float64 `json:"duration"`
}

type asepriteFile struct {
	Frames json.RawMessage `json:"frames"`
	Meta   struct {
		FrameTags []struct {
			Name      string `json:"name"`
			From      int    `json:"from"`
			To        int    `json:"to"`
			Direction string `json:"direction"`
		} `json:"frameTags"`
	} `json:"meta"`
}

// ParseAseprite reads an Aseprite JSON sheet file, as Aseprite, LibreSprite
// and WarpEngine Paint export it beside the sheet. Its frames may be an
// object keyed by frame name, read in the file's order, or an array; each
// frame's duration is in milliseconds in the file and in seconds in the
// result. A tag with no direction plays forward. It returns an error for
// malformed JSON, a file with no frames, and a tag whose range falls outside
// the frames or whose direction is unknown.
func ParseAseprite(data []byte) (SheetData, error) {
	var f asepriteFile
	if err := json.Unmarshal(data, &f); err != nil {
		return SheetData{}, fmt.Errorf("sprite: aseprite json: %w", err)
	}
	frames, err := parseFrames(f.Frames)
	if err != nil {
		return SheetData{}, err
	}
	if len(frames) == 0 {
		return SheetData{}, errors.New("sprite: aseprite json has no frames")
	}
	out := SheetData{Frames: frames, Tags: make(map[string]Tag, len(f.Meta.FrameTags))}
	for _, t := range f.Meta.FrameTags {
		dir := t.Direction
		if dir == "" {
			dir = DirForward
		}
		switch dir {
		case DirForward, DirReverse, DirPingPong, DirPingPongReverse:
		default:
			return SheetData{}, fmt.Errorf("sprite: aseprite tag %q: unknown direction %q", t.Name, t.Direction)
		}
		if t.From < 0 || t.To < t.From || t.To >= len(frames) {
			return SheetData{}, fmt.Errorf("sprite: aseprite tag %q: frames %d..%d outside 0..%d", t.Name, t.From, t.To, len(frames)-1)
		}
		out.Tags[t.Name] = Tag{From: t.From, To: t.To, Direction: dir}
	}
	return out, nil
}

// parseFrames reads the frames value of an Aseprite file, an object (in key
// order) or an array.
func parseFrames(raw json.RawMessage) ([]Frame, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	var entries []asepriteFrame
	switch raw[0] {
	case '[':
		if err := json.Unmarshal(raw, &entries); err != nil {
			return nil, fmt.Errorf("sprite: aseprite frames: %w", err)
		}
	case '{':
		dec := json.NewDecoder(bytes.NewReader(raw))
		if _, err := dec.Token(); err != nil {
			return nil, fmt.Errorf("sprite: aseprite frames: %w", err)
		}
		for dec.More() {
			if _, err := dec.Token(); err != nil {
				return nil, fmt.Errorf("sprite: aseprite frames: %w", err)
			}
			var e asepriteFrame
			if err := dec.Decode(&e); err != nil {
				return nil, fmt.Errorf("sprite: aseprite frames: %w", err)
			}
			entries = append(entries, e)
		}
	default:
		return nil, errors.New("sprite: aseprite frames is neither an object nor an array")
	}
	out := make([]Frame, len(entries))
	for i, e := range entries {
		out[i] = Frame{
			Rect:     inkbase.Rectangle{X: e.Frame.X, Y: e.Frame.Y, W: e.Frame.W, H: e.Frame.H},
			Duration: e.Duration / 1000,
		}
	}
	return out, nil
}
