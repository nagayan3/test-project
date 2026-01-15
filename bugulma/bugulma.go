package bugulma

import "fmt"

type bugulma struct {
	color string
	taste string
}

func New(newColor string, newTaste string) *bugulma {
	return &bugulma{
		color: newColor,
		taste: newTaste,
	}
}

func (b bugulma) InfoOfAlco() {
	fmt.Println("Бугульма цвета:", b.color, "Бугульма вкуса:", b.taste)
}
