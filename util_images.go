package stereogram

import (
	"image"
	"image/color"
	"math/rand"
)

func fillImage(dx, dy int, col func() color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, dx, dy))
	for x := range dx {
		for y := range dy {
			img.Set(x, y, col())
		}
	}
	return img
}

func randomFullColor() color.Color {
	return color.RGBA{
		R: uint8(rand.Intn(256)),
		G: uint8(rand.Intn(256)),
		B: uint8(rand.Intn(256)),
		A: 255,
	}
}

func randomGreyColor() color.Color {
	v := uint8(rand.Intn(256))
	return color.RGBA{
		R: v,
		G: v,
		B: v,
		A: 255,
	}
}
func randomBWColor() color.Color {
	var v uint8
	if rand.Float64() > 0.5 {
		v = 255
	} else {
		v = 0
	}
	return color.RGBA{
		R: v,
		G: v,
		B: v,
		A: 255,
	}
}
