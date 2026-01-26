package figures

import "math"

type Triangle struct {
	A, B, C float64
}

func NewTriangle(a, b, c float64) *Triangle {
	return &Triangle{A: a, B: b, C: c}
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	return math.Sqrt(p * (p - t.A) * (p - t.B) * (p - t.C))
}
