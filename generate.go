package stereogram

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

func Generate(col Source[color.Color], depth Source[float64], dimensions Dimensions, pixelShift float64) ([]image.Image, error) {
	err := validateDepth(depth, dimensions)
	if err != nil {
		return nil, err
	}
	err = validateCol(col, dimensions)
	if err != nil {
		return nil, err
	}

	frames := make([]image.Image, dimensions.Frames)
	for i := range frames {
		img := image.NewRGBA64(image.Rect(0, 0, dimensions.Width, dimensions.Height))
		for y := range dimensions.Height {
			for x := range dimensions.Width {
				if x < dimensions.Period {
					c, err := col.At(x, y, i)
					if err != nil {
						return nil, err
					}
					img.Set(x, y, c)
				} else {
					d, err := depth.At(x, y, i)
					if err != nil {
						return nil, err
					}
					px := x - dimensions.Period + int(math.Round((1-d)*pixelShift))
					img.Set(x, y, img.At(px, y))
				}
			}
		}
		frames[i] = img
	}
	return frames, nil
}

func validateDepth(depth Source[float64], dimensions Dimensions) error {
	if depth.Dx() != dimensions.Width {
		return fmt.Errorf("for depth, expected x dim %d but got %d", dimensions.Width, depth.Dx())
	}
	if depth.Dy() != dimensions.Height {
		return fmt.Errorf("for depth, expected y dim %d but got %d", dimensions.Height, depth.Dy())
	}
	if depth.Dt() != dimensions.Frames {
		return fmt.Errorf("for depth, expected t dim %d but got %d", dimensions.Frames, depth.Dt())
	}
	return nil
}

func validateCol(col Source[color.Color], dimensions Dimensions) error {
	if col.Dx() != dimensions.Period {
		return fmt.Errorf("for color, expected x dim %d but got %d", dimensions.Period, col.Dx())
	}
	if col.Dy() != dimensions.Height {
		return fmt.Errorf("for color, expected y dim %d but got %d", dimensions.Height, col.Dy())
	}
	if col.Dt() != dimensions.Frames {
		return fmt.Errorf("for color, expected t dim %d but got %d", dimensions.Frames, col.Dt())
	}
	return nil
}
