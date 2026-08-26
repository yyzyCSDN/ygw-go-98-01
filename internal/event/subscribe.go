package event

import (
	"reflect"
)

func (b *Bus) Unsubscribe(topic string, target Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	handlers := b.handlers[topic]
	filtered := handlers[:0]
	targetPointer := reflect.ValueOf(target).Pointer()
	for _, handler := range handlers {
		if reflect.ValueOf(handler).Pointer() == targetPointer {
			continue
		}
		filtered = append(filtered, handler)
	}
	b.handlers[topic] = filtered
}
