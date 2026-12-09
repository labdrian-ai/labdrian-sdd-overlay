package workspec

// File is a work spec as the guard reads it: the absolute path that was read and its text.
type File struct {
	Path string
	Text string
}
