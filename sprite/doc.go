// Package sprite holds the picture types characters, items, scene layers
// and props are drawn with.
//
// # Pictures
//
// A [Picture] is what an image slot shows: a still or a sequence of frames
// cut from one sheet, with further layer sheets drawn over it. It names its
// sheet and its layers, the way its artwork faces, how
// many frames it plays, which frame shows after so many seconds, where that
// frame is on the sheet, and how long one pass takes. Two types are
// Pictures.
//
// A [Sprite] is a sheet and the frames cut from it, listed by hand, in
// order, at FrameTime seconds each, looping or holding the last. No frames
// means the whole sheet is the one frame, so a still item and a walking
// character are the same type.
//
// An [SpriteAnimation] is a strip: phases drawn side by side at equal width in
// one row, as LibreSprite's sheet export and WarpEngine Paint's export lay
// them out. Frames says how many phases there are, FPS how fast they play,
// and Mode how: [PlayLoop], [PlayOnce] (holding the last) or
// [PlayPingPong]:
//
//	walk := &sprite.SpriteAnimation{Sheet: walkSheet, Frames: 8, FPS: 12}
//
// # Aseprite data
//
// Aseprite, LibreSprite and Paint write a JSON file beside the sheet with
// every frame's rectangle and duration and the frameTags. [ParseAseprite]
// reads it into a [SheetData] — frames as an object (in the file's order)
// or an array, durations in seconds, [Tag] ranges with their direction. An
// SpriteAnimation with Data takes its frames and timing from that file once the
// engine has read it and called [SpriteAnimation.Bind]; its Tag plays one range,
// forward, reverse or ping-pong, so one sheet holds several poses:
//
//	idle := &sprite.SpriteAnimation{Sheet: officer, Data: officerJSON, Tag: "idle"}
//
// [SpriteAnimation.Check] reports what cannot play as written: [ErrMissingTag]
// for a Tag the Data lacks, [ErrStripWidth] for a strip whose width Frames
// does not divide.
//
// # Layers
//
// Both types take Layers: further sheets the size of Sheet, cut into the
// same frames, played on the same clock and drawn over the sheet in order,
// so a picture can be several PNGs — or several multi-phase strips — on
// top of each other:
//
//	walk := &sprite.SpriteAnimation{Sheet: body, Layers: []*inkbase.Asset{coat, eyes}, Frames: 8, FPS: 12}
//
// [CheckLayers] reports [ErrLayerSize] for a layer whose size is not the
// sheet's.
//
// # Poses and facing
//
// A character has one Picture per [Pose] the art covers, and the engine
// picks the pose: PoseWalk while it moves, PoseTalk while its line is up,
// PoseWait once it has stood still for [WaitAfter] seconds, PoseIdle
// otherwise — or the one SetPose holds until the character next walks or
// speaks. A pose the art does not cover falls back to PoseIdle.
//
// Direction is not a second sheet. A Picture says which way its artwork
// [Facing] looks, the character remembers the way it last moved, and the
// frame is mirrored when the two differ, so one walk cycle serves both
// directions.
package sprite
