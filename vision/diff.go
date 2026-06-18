package vision

import (
	"fmt"
	"math"

	"gocv.io/x/gocv"

	"github.com/shaw-s-yu/klicker-go/vision/capture"
)

// Delta represents per-pixel change summary between two frames.
// BBox is the axis-aligned bounding box of the changed region, or nil if no pixels exceed threshold.
type Delta struct {
	ChangedPixels int
	TotalPixels   int
	BBox          *BBox
}

// BBox represents a bounding box
type BBox struct {
	X      int
	Y      int
	Width  int
	Height int
}

// Fraction returns the fraction of pixels that changed
func (d *Delta) Fraction() float64 {
	if d.TotalPixels == 0 {
		return 0.0
	}
	return float64(d.ChangedPixels) / float64(d.TotalPixels)
}

// FrameDiff returns a Delta describing where curr differs from prev.
// A pixel is considered "changed" when its grayscale absolute difference is >= threshold
// (default 10 on a 0-255 scale, ignoring very mild noise).
func FrameDiff(prev, curr capture.Frame, threshold int) (*Delta, error) {
	if prev.Image.Rows() != curr.Image.Rows() || prev.Image.Cols() != curr.Image.Cols() {
		return nil, fmt.Errorf("frame shapes differ: prev=%dx%d curr=%dx%d",
			prev.Image.Cols(), prev.Image.Rows(),
			curr.Image.Cols(), curr.Image.Rows())
	}

	prevGray := gocv.NewMat()
	defer prevGray.Close()
	currGray := gocv.NewMat()
	defer currGray.Close()

	gocv.CvtColor(prev.Image, &prevGray, gocv.ColorBGRToGray)
	gocv.CvtColor(curr.Image, &currGray, gocv.ColorBGRToGray)

	diff := gocv.NewMat()
	defer diff.Close()
	gocv.AbsDiff(prevGray, currGray, &diff)

	mask := gocv.NewMat()
	defer mask.Close()
	gocv.Threshold(diff, &mask, float32(threshold), 255, gocv.ThresholdBinary)

	changed := gocv.CountNonZero(mask)
	total := mask.Rows() * mask.Cols()

	var bbox *BBox
	if changed > 0 {
		// Find bounding box of non-zero pixels
		minX, minY, maxX, maxY := math.MaxInt32, math.MaxInt32, 0, 0

		for y := 0; y < mask.Rows(); y++ {
			for x := 0; x < mask.Cols(); x++ {
				if mask.GetUCharAt(y, x) > 0 {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
					if y < minY {
						minY = y
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}

		bbox = &BBox{
			X:      minX,
			Y:      minY,
			Width:  maxX - minX + 1,
			Height: maxY - minY + 1,
		}
	}

	return &Delta{
		ChangedPixels: changed,
		TotalPixels:   total,
		BBox:          bbox,
	}, nil
}
