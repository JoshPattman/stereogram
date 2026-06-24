package stereogram

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"slices"
)

func NewImagesSource(imgs ...image.Image) (Source[color.Color], error) {
	if len(imgs) == 0 {
		return nil, ErrNoImages
	}
	for _, img := range imgs {
		if img == nil {
			return nil, ErrImageIsNil
		}
	}
	dx := imgs[0].Bounds().Dx()
	dy := imgs[0].Bounds().Dy()

	for _, img := range imgs {
		if img.Bounds().Dx() != dx || img.Bounds().Dy() != dy {
			return nil, ErrDimensionsDontMatch
		}
	}

	return &imgSource{slices.Clone(imgs)}, nil
}

type RandomFillType uint8

const (
	FillFullColor RandomFillType = iota
	FillGreyscale
	FillBlandAndWhite
)

func NewRandomPixelsSource(dx, dy, dt int, fill RandomFillType, randomiseEachFrame bool) (Source[color.Color], error) {
	if dx <= 0 || dy <= 0 {
		return nil, ErrInvalidDimension
	}
	if dt <= 0 {
		return nil, ErrInvalidTime
	}
	imgs := make([]image.Image, dt)
	for i := range imgs {
		var f func() color.Color
		switch fill {
		case FillFullColor:
			f = randomFullColor
		case FillGreyscale:
			f = randomGreyColor
		case FillBlandAndWhite:
			f = randomBWColor
		}
		if !randomiseEachFrame && i > 0 {
			imgs[i] = imgs[0]
		} else {
			imgs[i] = fillImage(dx, dy, f)
		}
	}
	return NewImagesSource(imgs...)
}

type imgSource struct {
	images []image.Image
}

func (s *imgSource) At(x, y, t int) (color.Color, error) {
	if t < 0 || t >= s.Dt() {
		return nil, errors.Join(fmt.Errorf("%d", t), ErrTimeOutOfBounds)
	}
	if x < 0 || y < 0 || x >= s.Dx() || y >= s.Dy() {
		return nil, errors.Join(fmt.Errorf("(%d,%d)", x, y), ErrCoordinateOutOfBounds)
	}
	return s.images[t].At(x, y), nil
}

func (s *imgSource) Dx() int {
	return s.images[0].Bounds().Dx()
}

func (s *imgSource) Dy() int {
	return s.images[0].Bounds().Dy()
}

func (s *imgSource) Dt() int {
	return len(s.images)
}
