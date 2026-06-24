package stereogram

func Invert(source Source[float64]) Source[float64] {
	return &invertedSource{source}
}

type invertedSource struct {
	source Source[float64]
}

func (s *invertedSource) At(x, y, t int) (float64, error) {
	val, err := s.source.At(x, y, t)
	if err != nil {
		return 0, err
	}
	return 1 - val, nil
}

func (s *invertedSource) Dx() int {
	return s.source.Dx()
}

func (s *invertedSource) Dy() int {
	return s.source.Dy()
}

func (s *invertedSource) Dt() int {
	return s.source.Dt()
}
