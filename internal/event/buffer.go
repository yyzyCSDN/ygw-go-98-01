package event

type Gate struct {
	sem chan struct{}
}

func NewGate(limit int) *Gate {
	if limit < 1 {
		limit = 1
	}
	return &Gate{sem: make(chan struct{}, limit)}
}

func (g *Gate) Acquire() {
	g.sem <- struct{}{}
}

func (g *Gate) Release() {
	<-g.sem
}

func (b *Bus) PublishBounded(topic string, payload any, gate *Gate) {
	if gate != nil {
		gate.Acquire()
		defer gate.Release()
	}
	b.Publish(topic, payload)
}
