package shape

import "fmt"

type Shape interface {
	Area() float64
	Perimeter() float64
}

func PrintShapeInfo(s Shape) {
	fmt.Printf("Периметр: %.2f\n", s.Perimeter())
	fmt.Printf("Площадь: %.2f\n", s.Area())
}