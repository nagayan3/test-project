package main

import (
	"fmt"
	"testGit/bugs"
	"testGit/bugulma"
	"testGit/mods"
)

func main() {
	fmt.Println("Hello world")

	mods.ModOne()

	chucha := bugs.New("Кирилл", 17, "Мальчик")

	chucha.InfaOChele()

	bug := bugulma.New("Понос", "Обосранной травы")

	bug.InfoOfAlco()
}
