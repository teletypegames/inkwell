package inkbase

// Asset is a picture on the asset filesystem: a scene's background, a
// stage's, a sprite's sheet.
type Asset struct {
	Name string
	Path string
}

// GetName returns the asset's Name, its key in the registry.
func (a Asset) GetName() string { return a.Name }

// TypeLabel returns "asset", the kind used in log and panic messages.
func (a Asset) TypeLabel() string { return "asset" }
