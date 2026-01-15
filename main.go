package main

import (
	"fmt"
	"testGit/bugs"
	"testGit/mods"
)

func main() {
	fmt.Println("Hello world")

	mods.ModOne()

	chucha := bugs.New("Кирилл", 17, "Мальчик")

	chucha.InfaOChele()
}
