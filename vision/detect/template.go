package detect

import (
	"fmt"

	"gocv.io/x/gocv"
)

// Match represents a single template match within a frame.
// Coordinates are in pixels, origin at the top-left of the frame.
type Match struct {
	X      int
	Y      int
	Width  int
	Height int
	Score  float64
}

// Center returns the center coordinates of the match
func (m *Match) Center() (int, int) {
	return m.X + m.Width/2, m.Y + m.Height/2
}

// BBox returns the bounding box as (x, y, width, height)
func (m *Match) BBox() (int, int, int, int) {
	return m.X, m.Y, m.Width, m.Height
}

// FindTemplate finds the best template match in frame if its score >= threshold.
// Uses normalized cross-correlation (TM_CCOEFF_NORMED).
// Returns the single best match, or nil if no location meets the threshold.
func FindTemplate(frame, template gocv.Mat, threshold float64) (*Match, error) {
	if frame.Channels() != 3 || template.Channels() != 3 {
		return nil, fmt.Errorf("frame and template must be BGR images")
	}

	if template.Rows() > frame.Rows() || template.Cols() > frame.Cols() {
		return nil, nil // Template larger than frame, no match possible
	}

	result := gocv.NewMat()
	defer result.Close()

	gocv.MatchTemplate(frame, template, &result, gocv.TmCcoeffNormed, gocv.NewMat())

	_, maxVal, _, maxLoc := gocv.MinMaxLoc(result)

	if maxVal < threshold {
		return nil, nil
	}

	return &Match{
		X:      maxLoc.X,
		Y:      maxLoc.Y,
		Width:  template.Cols(),
		Height: template.Rows(),
		Score:  maxVal,
	}, nil
}
