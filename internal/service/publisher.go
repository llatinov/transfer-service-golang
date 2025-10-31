package service

import "fmt"

type EventPublisher interface {
	Publish(event string) error
}

type MockPublisher struct{}

func (m *MockPublisher) Publish(event string) error {
	fmt.Println("[EVENT]", event)
	return nil
}
