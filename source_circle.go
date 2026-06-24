package stereogram

import "math"

func NewCircleSource(x, y, t int) Source[float64] {
	return &circleSource{x, y, t}
}

type circleSource struct {
	dx int
	dy int
	dt int
}

func (s *circleSource) At(x, y, t int) (float64, error) {
	cx := s.dx / 2
	cy := s.dy / 2
	ct := s.dt / 2

	dist := math.Sqrt(float64((x-cx)*(x-cx) + (y-cy)*(y-cy) + (t-ct)*(t-ct)))
	edgeDist := min(cx, cy)
	if dist/float64(edgeDist) < 0.5 {
		return 1, nil
	} else {
		return 0, nil
	}

}

func (s *circleSource) Dx() int { return s.dx }
func (s *circleSource) Dy() int { return s.dy }
func (s *circleSource) Dt() int { return s.dt }
