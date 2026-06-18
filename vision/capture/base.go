package capture

import "gocv.io/x/gocv"

// Frame represents a single captured frame.
// Image is a BGR Mat (OpenCV's native layout).
type Frame struct {
	Image    gocv.Mat
	Sequence int
}

// Height returns the frame height in pixels
func (f *Frame) Height() int {
	return f.Image.Rows()
}

// Width returns the frame width in pixels
func (f *Frame) Width() int {
	return f.Image.Cols()
}

// Close releases the underlying image memory
func (f *Frame) Close() error {
	return f.Image.Close()
}

// FrameSource is an interface for frame providers
type FrameSource interface {
	// Frames returns a channel that yields frames
	Frames() <-chan Frame

	// Close releases any resources
	Close() error
}
