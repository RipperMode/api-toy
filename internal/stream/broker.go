package stream

import (
	"context"
	"sync"
)

type Client struct {
	ID   string
	Ch   chan []byte
	Done chan struct{}
}

type Broker struct {
	mu      sync.RWMutex
	clients map[string]*Client
}

func NewBroker() *Broker {
	return &Broker{clients: make(map[string]*Client)}
}

func (b *Broker) Register(id string) *Client {
	b.mu.Lock()
	defer b.mu.Unlock()
	c := &Client{ID: id, Ch: make(chan []byte, 16), Done: make(chan struct{})}
	b.clients[id] = c
	return c
}

func (b *Broker) Deregister(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if c, ok := b.clients[id]; ok {
		delete(b.clients, id)
		close(c.Done)
		close(c.Ch)
	}
}

func (b *Broker) Broadcast(msg []byte) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, c := range b.clients {
		select {
		case c.Ch <- msg:
		default: // drop if slow
		}
	}
}

func (b *Broker) Shutdown(ctx context.Context) {
	b.mu.Lock()
	for id, c := range b.clients {
		delete(b.clients, id)
		close(c.Done)
		close(c.Ch)
	}
	b.mu.Unlock()
}
