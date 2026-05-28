package pubsub_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/pubsub"
)

const receiveTimeout = 100 * time.Millisecond

func requireReceive(t *testing.T, ch <-chan domain.Comment) domain.Comment {
	t.Helper()
	select {
	case comment, ok := <-ch:
		require.True(t, ok, "receive problem: channel closed unexpectedly")
		return comment
	case <-time.After(receiveTimeout):
		t.Fatal("timed out waiting for comment")
		return domain.Comment{}
	}
}

func requireNoReceive(t *testing.T, ch <-chan domain.Comment) {
	t.Helper()
	select {
	case c, ok := <-ch:
		if ok {
			t.Fatalf("unexpected comment received: %+v", c)
		}
	case <-time.After(receiveTimeout):
	}
}

func TestPubSub_SubscribeAndReceive(t *testing.T) {
	t.Parallel()

	ps := pubsub.New()
	ch, _ := ps.Subscribe("default-post-id")

	published := domain.Comment{ID: "default-comment-id", PostID: "default-post-id"}
	ps.Publish("default-post-id", published)

	got := requireReceive(t, ch)
	assert.Equal(t, published.ID, got.ID)
}

func TestPubSub_UnsubscribeClosesChannel(t *testing.T) {
	t.Parallel()

	ps := pubsub.New()
	ch, unsubscribe := ps.Subscribe("default-post-id")
	unsubscribe()
	select {
	case _, ok := <-ch:
		assert.False(t, ok, "unsubscribe problem: channel should be closed")
	case <-time.After(receiveTimeout):
		t.Fatal("unsubscribe problem: channel not closed")
	}
}

func TestPubSub_MultipleSubscribers(t *testing.T) {
	t.Parallel()

	ps := pubsub.New()
	ch1, _ := ps.Subscribe("default-post-id")
	ch2, _ := ps.Subscribe("default-post-id")

	published := domain.Comment{ID: "default-comment-id", PostID: "default-post-id"}
	ps.Publish("default-post-id", published)

	got1 := requireReceive(t, ch1)
	got2 := requireReceive(t, ch2)
	assert.Equal(t, published.ID, got1.ID)
	assert.Equal(t, published.ID, got2.ID)
}

func TestPubSub_PublishToWrongPost(t *testing.T) {
	t.Parallel()

	ps := pubsub.New()
	ch, _ := ps.Subscribe("default-post-id")

	ps.Publish("default-other-post-id", domain.Comment{ID: "default-comment-id"})

	requireNoReceive(t, ch)
}

func TestPubSub_PublishWithNoSubscribers(t *testing.T) {
	t.Parallel()

	ps := pubsub.New()
	assert.NotPanics(t, func() {
		ps.Publish("default-post-id", domain.Comment{ID: "default-comment-id"})
	})
}

func TestPubSub_SlowSubscriberDoesNotBlockPublish(t *testing.T) {
	t.Parallel()

	ps := pubsub.New()
	ch, _ := ps.Subscribe("default-post-id")

	comment := domain.Comment{ID: "default-comment-id", PostID: "default-post-id"}

	ps.Publish("default-post-id", comment)
	done := make(chan struct{})
	go func() {
		ps.Publish("default-post-id", comment)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(receiveTimeout):
		t.Fatal("publish blocked on full channel")
	}
	requireReceive(t, ch)
}
