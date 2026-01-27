package methods

import (
	"fmt"
)

// Заглушка, иммитирующая проведение оплаты через банк

type EmailSender struct{}

func NewEmailSender() EmailSender {
	return EmailSender{}
}

func (s *EmailSender) Send(n Notification) error {
	fmt.Printf("[EMAIL] To: %s | Message: %s\n", n.To, n.Message)
	return nil
}
