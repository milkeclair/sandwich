package host

type videoOptions struct {
	clipInfo
	Enabled               bool
	FPS, Limit, PreviewID int
}

type coordinates struct {
	Screen, Generation, X, Y int
}

type keyState struct {
	Code string
	Down bool
}

type clipInfo struct {
	Sync  bool
	Value string
}

type command struct {
	videoOptions
	coordinates
	keyState
	Kind    string
	Expired bool
}
