package stereogram

import (
	"errors"
	"fmt"
)

func Tile[T any](source Source[T], tx int, ty int, tt int) (Source[T], error) {
	if source == nil {
		return nil, ErrSourceIsNil
	}
	if tx <= 0 || ty <= 0 || tt <= 0 {
		return nil, errors.Join(fmt.Errorf("(%d,%d,%d)", tx, ty, tt), ErrInvalidTileCount)
	}
	return &tilingSource[T]{source, tx, ty, tt}, nil
}

type tilingSource[T any] struct {
	source Source[T]
	tx     int
	ty     int
	tt     int
}

func (s *tilingSource[T]) At(x, y, t int) (T, error) {
	if t < 0 || t >= s.Dt() {
		return *new(T), errors.Join(fmt.Errorf("%d", t), ErrTimeOutOfBounds)
	}
	if x < 0 || y < 0 || x >= s.Dx() || y >= s.Dy() {
		return *new(T), errors.Join(fmt.Errorf("(%d,%d)", x, y), ErrCoordinateOutOfBounds)
	}
	return s.source.At(x%s.source.Dx(), y%s.source.Dy(), t%s.source.Dt())
}

func (s *tilingSource[T]) Dx() int {
	return s.source.Dx() * s.tx
}

func (s *tilingSource[T]) Dy() int {
	return s.source.Dy() * s.ty
}

func (s *tilingSource[T]) Dt() int {
	return s.source.Dt() * s.tt
}
