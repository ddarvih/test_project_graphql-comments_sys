package pubsub

import (
	"sync"

	"github.com/ddarvih/comments-sys/internal/domain"
)

type PubSub struct {
	mu          sync.RWMutex
	subscribers map[string][]chan domain.Comment
}

func New() *PubSub {
	return &PubSub{
		subscribers: make(map[string][]chan domain.Comment),
	}
}

func (ps *PubSub) Subscribe(postID string) (<-chan domain.Comment, func()) {
	ch := make(chan domain.Comment, 1)

	ps.mu.Lock()
	ps.subscribers[postID] = append(ps.subscribers[postID], ch)
	ps.mu.Unlock()

	unsubscribe := func() {
		ps.mu.Lock()
		defer ps.mu.Unlock()

		subs := ps.subscribers[postID]
		for i, s := range subs {
			if s == ch {
				ps.subscribers[postID] = append(subs[:i], subs[i+1:]...)
				if len(ps.subscribers[postID]) == 0 {
					delete(ps.subscribers, postID)
				}
				close(ch)
				return
			}
		}
	}

	return ch, unsubscribe
}

func (ps *PubSub) Publish(postID string, comment domain.Comment) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	for _, ch := range ps.subscribers[postID] {
		select {
		case ch <- comment:
		default:
		}
	}
}
