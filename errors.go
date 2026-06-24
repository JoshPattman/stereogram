package stereogram

import (
	"errors"
	"fmt"
)

var (
	ErrColorTooWide = errors.New("the color map must be at maximum the same width as the depth map")
)

var (
	ErrCoordinateOutOfBounds = errors.New("coordinate is out of bounds")
	ErrTimeOutOfBounds       = errors.New("time is out of bounds")
)
var (
	ErrInvalidTileCount = errors.New("that is an invalid number of tiles")
	ErrSourceIsNil      = errors.New("all sub-sources must not be nil")
)

var (
	ErrDimensionsDontMatch = errors.New("image dimensions are not all the same")
	ErrNoImages            = errors.New("need at least one image to produce an image source")
	ErrImageIsNil          = errors.New("all images msut not be nil")
	ErrInvalidDimension    = errors.New("that is an invalid dimension value")
	ErrInvalidTime         = errors.New("that is an invalid time value")
)

func errSequenceLengthsNotCompatible(colLength, depthLength int) error {
	return fmt.Errorf("the sequence lengths %d (color) and %d (depth) are not compatible - they must either be the same or at least one must be 1", colLength, depthLength)
}

func errHeightNotDivisible(colHeight int, depthHeight int) error {
	return fmt.Errorf("the height of the depth map (%d)  must be equal to or divisible by the height of the color map (%d)", depthHeight, colHeight)
}
