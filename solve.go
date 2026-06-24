package stereogram

import (
	"errors"
	"fmt"
)

type DimensionsConstraints struct {
	DepthWidth  int
	DepthHeight int
	DepthFrames int

	ColorHeight int
	ColorWidth  int
	ColorFrames int
}

type Dimensions struct {
	Width  int
	Period int
	Height int
	Frames int
}

type TilingInstructions struct {
	ColorVerticalTiling int
	ColorFrameTiling    int
	DepthFrameTiling    int
	ResultingDimensions Dimensions
}

// Infer dimensions from the constraints provided.
// If a value is specified to be 0, it is assumed that the caller can generate with any value (not constrained).
func SolveDimensions(constraints DimensionsConstraints) (TilingInstructions, error) {
	// Infer heights to be the same when not specified
	if constraints.DepthHeight == 0 && constraints.ColorHeight != 0 {
		constraints.DepthHeight = constraints.ColorHeight
	}
	if constraints.ColorHeight == 0 && constraints.DepthHeight != 0 {
		constraints.ColorHeight = constraints.DepthHeight
	}

	// Infer the period if not specified
	if constraints.ColorWidth == 0 && constraints.DepthWidth >= 8 {
		constraints.ColorWidth = constraints.DepthWidth / 8
	}

	// Infer frame counts
	if constraints.ColorFrames == 0 {
		constraints.ColorFrames = constraints.DepthFrames
	}
	if constraints.DepthFrames == 0 {
		constraints.DepthFrames = constraints.ColorFrames
	}

	// Check that all required dimensions are present
	if constraints.DepthWidth == 0 {
		return TilingInstructions{}, errors.New("could not infer width for depth map")
	}
	if constraints.DepthHeight == 0 {
		return TilingInstructions{}, errors.New("could not infer height for depth map")
	}
	if constraints.DepthFrames == 0 {
		return TilingInstructions{}, errors.New("could not infer frames for depth map")
	}
	if constraints.ColorWidth == 0 {
		return TilingInstructions{}, errors.New("could not infer width for color map")
	}
	if constraints.ColorHeight == 0 {
		return TilingInstructions{}, errors.New("could not infer height for color map")
	}
	if constraints.ColorFrames == 0 {
		return TilingInstructions{}, errors.New("could not infer frames for color map")
	}

	// Ensure that frame counts are divisible
	if constraints.ColorFrames > constraints.DepthFrames {
		if constraints.ColorFrames%constraints.DepthFrames != 0 {
			return TilingInstructions{}, fmt.Errorf("frame counts are not divisible: %d (depth) and %d (color)", constraints.DepthFrames, constraints.ColorFrames)
		}
	} else {
		if constraints.DepthFrames%constraints.ColorFrames != 0 {
			return TilingInstructions{}, fmt.Errorf("frame counts are not divisible: %d (depth) and %d (color)", constraints.DepthFrames, constraints.ColorFrames)
		}
	}

	// Ensure color height is compatible with full height
	if constraints.ColorHeight > constraints.DepthHeight {
		return TilingInstructions{}, fmt.Errorf("color height (%d) cannot be larger than depth height (%d)", constraints.ColorHeight, constraints.DepthHeight)
	}
	if constraints.DepthHeight%constraints.ColorHeight != 0 {
		return TilingInstructions{}, fmt.Errorf("depth height (%d) must be divisible or equal to color height (%d)", constraints.DepthHeight, constraints.ColorHeight)
	}

	// Collect
	dims := Dimensions{
		Width:  constraints.DepthWidth,
		Period: constraints.ColorWidth,
		Height: constraints.DepthHeight,
		Frames: max(constraints.ColorFrames, constraints.DepthFrames),
	}

	instructions := TilingInstructions{
		ColorVerticalTiling: dims.Height / constraints.ColorHeight,
		ColorFrameTiling:    dims.Frames / constraints.ColorFrames,
		DepthFrameTiling:    dims.Frames / constraints.DepthFrames,
		ResultingDimensions: dims,
	}

	return instructions, nil
}
