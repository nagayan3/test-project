package bugs

import "fmt"

type chel struct {
	name string
	age  int
	sex  string
}

func New(currentName string, currentAge int, currentSex string) *chel {
	return &chel{
		name: currentName,
		age:  currentAge,
		sex:  currentSex,
	}
}

func (c chel) InfaOChele() {
	fmt.Println("Нашего чубрика зовут:", c.name, "Чубрику вот столько лет:", c.age, "Эта особь:", c.sex)
}
