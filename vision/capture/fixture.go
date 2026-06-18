package capture

import (
	"fmt"

	"gocv.io/x/gocv"
)

// FixtureFrameSource yields frames loaded from PNG files on disk.
// Use in tests and the CLI's --frame mode.
type FixtureFrameSource struct {
	paths []string
}

// NewFixtureFrameSource creates a fixture source from file paths
func NewFixtureFrameSource(paths []string) (*FixtureFrameSource, error) {
	// Validate all paths exist
	for _, path := range paths {
		img := gocv.IMRead(path, gocv.IMReadColor)
		if img.Empty() {
			return nil, fmt.Errorf("fixture frame not found or cannot be decoded: %s", path)
		}
		img.Close()
	}

	return &FixtureFrameSource{
		paths: paths,
	}, nil
}

// Frames returns a channel yielding frames from the fixture files
func (f *FixtureFrameSource) Frames() <-chan Frame {
	ch := make(chan Frame)

	go func() {
		defer close(ch)
		for i, path := range f.paths {
			img := gocv.IMRead(path, gocv.IMReadColor)
			if img.Empty() {
				// Should not happen since we validated in constructor
				continue
			}
			ch <- Frame{
				Image:    img,
				Sequence: i,
			}
		}
	}()

	return ch
}

// Close releases resources (no-op for fixture source)
func (f *FixtureFrameSource) Close() error {
	return nil
}
