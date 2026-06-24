package stereogram

import "image/color"

func GreyVal(source Source[color.Color]) (Source[float64], error) {
	if source == nil {
		return nil, ErrSourceIsNil
	}
	return &greySource{source}, nil
}

type greySource struct {
	source Source[color.Color]
}

func (s *greySource) At(x, y, t int) (float64, error) {
	c, err := s.source.At(x, y, t)
	if err != nil {
		return 0, err
	}
	r, g, b, _ := c.RGBA()
	lum := 0.299*float64(r) +
		0.587*float64(g) +
		0.114*float64(b)

	return lum / 65535.0, nil
}

func (s *greySource) Dx() int { return s.source.Dx() }
func (s *greySource) Dy() int { return s.source.Dy() }
func (s *greySource) Dt() int { return s.source.Dt() }
