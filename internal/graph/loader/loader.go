package loader

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ddarvih/comments-sys/internal/domain"
)

const batchWait = 1 * time.Millisecond

type ctxKey struct{}

type BatchFn func(ctx context.Context, parentIDs []string, limit int) (map[string]domain.CommentsPage, error)

type ReplyLoader struct {
	limit   int
	batchFn BatchFn

	mu    sync.Mutex
	batch *replyBatch
}

type replyBatch struct {
	keys    []string
	results map[string]domain.CommentsPage
	err     error
	done    chan struct{}
}

func New(limit int, fn BatchFn) *ReplyLoader {
	return &ReplyLoader{limit: limit, batchFn: fn}
}

func (l *ReplyLoader) Load(ctx context.Context, parentID string) (domain.CommentsPage, error) {
	l.mu.Lock()
	if l.batch == nil {
		l.batch = &replyBatch{done: make(chan struct{})}
		go l.fire(ctx, l.batch)
	}
	b := l.batch
	b.keys = append(b.keys, parentID)
	l.mu.Unlock()

	select {
	case <-b.done:
	case <-ctx.Done():
		return domain.CommentsPage{}, ctx.Err()
	}

	if b.err != nil {
		return domain.CommentsPage{}, b.err
	}
	page, ok := b.results[parentID]
	if !ok {
		return domain.CommentsPage{}, nil
	}
	return page, nil
}

func (l *ReplyLoader) fire(ctx context.Context, b *replyBatch) {
	defer close(b.done)
	defer func() {
		if r := recover(); r != nil {
			b.err = fmt.Errorf("batch loader panic: %v", r)
		}
	}()

	time.Sleep(batchWait)

	l.mu.Lock()
	l.batch = nil
	keys := b.keys
	l.mu.Unlock()

	b.results, b.err = l.batchFn(ctx, keys, l.limit)
}

func NewContext(ctx context.Context, loader *ReplyLoader) context.Context {
	return context.WithValue(ctx, ctxKey{}, loader)
}

func FromContext(ctx context.Context) *ReplyLoader {
	l, _ := ctx.Value(ctxKey{}).(*ReplyLoader)
	return l
}
