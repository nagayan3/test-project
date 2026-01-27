package methods

import (
	"fmt"
)

// Заглушка, иммитирующая проведение оплаты через PayPal

type PushSender struct{}

func NewPushSender() PushSender  {
	return PushSender{}
}

func (s *PushSender) Send(n Notification) error {
	fmt.Printf("[PUSH] To: %s | Message: %s\n", n.To, n.Message)
	return nil
}
