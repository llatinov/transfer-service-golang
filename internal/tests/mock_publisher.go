package tests

type MockPublisher struct {
	Events []string
}

func (d *MockPublisher) Publish(event string) error {
	d.Events = append(d.Events, event)
	return nil
}
