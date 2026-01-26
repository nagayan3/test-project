package main

import (
	"interfaces/shape"
	"interfaces/shape/figures"
)

func main() {
	r := figures.NewRectangle(3, 4)
	s := figures.NewSquare(3)
	c := figures.NewCircle(2.5)
	t := figures.NewTriangle(3, 4, 5)

	shape.PrintShapeInfo(r)
	shape.PrintShapeInfo(s)
	shape.PrintShapeInfo(c)
	shape.PrintShapeInfo(t)
}
