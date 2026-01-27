package methods

import (
	"fmt"
)

// Заглушка, иммитирующая проведение оплаты через крипто-кошелёк

type SMSSender struct{}

func NewSMSSender() SMSSender {
	return SMSSender{}
}

func (s *SMSSender) Send(n Notification) error {
	fmt.Printf("[SMS] To: %s | Message: %s\n", n.To, n.Message)
	return nil
}
