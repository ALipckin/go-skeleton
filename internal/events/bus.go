package events

import "log/slog"

type EventBus interface {
	Publish(event string)
	Subscribe(event string, handler func())
}

type eventBus struct{}

func NewEventBus() EventBus {
	slog.Info("EventBus created")

	return &eventBus{}
}

func (b *eventBus) Publish(event string) {
	slog.Info("event published", "event", event)
}

func (b *eventBus) Subscribe(event string, handler func()) {
	slog.Info("event subscribe", "event", event)
}
