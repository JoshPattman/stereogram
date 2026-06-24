package stereogram

type Source[T any] interface {
	At(x, y, t int) (T, error)
	Dx() int
	Dy() int
	Dt() int
}
