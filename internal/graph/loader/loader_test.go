package loader_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/graph/loader"
)

func TestReplyLoader_BatchesMultipleLoads(t *testing.T) {
	t.Parallel()

	var callCount atomic.Int32

	batchFn := func(_ context.Context, parentIDs []string, _ int) (map[string]domain.CommentsPage, error) {
		callCount.Add(1)
		result := make(map[string]domain.CommentsPage, len(parentIDs))
		for _, id := range parentIDs {
			result[id] = domain.CommentsPage{
				CommentItems: []domain.Comment{{ID: "default-comment-id", PostID: id}},
			}
		}
		return result, nil
	}

	l := loader.New(10, batchFn)
	ctx := context.Background()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		_, err := l.Load(ctx, "default-parent-1")
		require.NoError(t, err)
	}()
	go func() {
		defer wg.Done()
		_, err := l.Load(ctx, "default-parent-2")
		require.NoError(t, err)
	}()

	wg.Wait()
	assert.Equal(t, int32(1), callCount.Load(), "expected only one batchFn call")
}

func TestReplyLoader_ReturnsCorrectPagePerKey(t *testing.T) {
	t.Parallel()

	page1 := domain.CommentsPage{CommentItems: []domain.Comment{{ID: "default-comment-1"}}}
	page2 := domain.CommentsPage{CommentItems: []domain.Comment{{ID: "default-comment-2"}}}

	batchFn := func(_ context.Context, _ []string, _ int) (map[string]domain.CommentsPage, error) {
		return map[string]domain.CommentsPage{
			"default-parent-1": page1,
			"default-parent-2": page2,
		}, nil
	}

	l := loader.New(10, batchFn)
	ctx := context.Background()

	got1, err := l.Load(ctx, "default-parent-1")
	require.NoError(t, err)

	got2, err := l.Load(ctx, "default-parent-2")
	require.NoError(t, err)

	assert.Equal(t, "default-comment-1", got1.CommentItems[0].ID)
	assert.Equal(t, "default-comment-2", got2.CommentItems[0].ID)
}

func TestReplyLoader_MissingKeyReturnsEmptyPage(t *testing.T) {
	t.Parallel()

	batchFn := func(_ context.Context, _ []string, _ int) (map[string]domain.CommentsPage, error) {
		return map[string]domain.CommentsPage{}, nil
	}

	l := loader.New(10, batchFn)

	got, err := l.Load(context.Background(), "default-parent-id")
	require.NoError(t, err)
	assert.Empty(t, got.CommentItems)
}

func TestReplyLoader_ContextCancellation(t *testing.T) {
	t.Parallel()

	batchFn := func(_ context.Context, _ []string, _ int) (map[string]domain.CommentsPage, error) {
		time.Sleep(200 * time.Millisecond)
		return nil, nil
	}

	l := loader.New(10, batchFn)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := l.Load(ctx, "default-parent-id")
	assert.ErrorIs(t, err, context.Canceled)
}

func TestReplyLoader_PanicInBatchFn(t *testing.T) {
	t.Parallel()

	batchFn := func(_ context.Context, _ []string, _ int) (map[string]domain.CommentsPage, error) {
		panic("default panic in batchFn")
	}

	l := loader.New(10, batchFn)

	_, err := l.Load(context.Background(), "default-parent-id")
	require.Error(t, err, "panic in batchFn expected as error, not propagated")
	assert.Contains(t, err.Error(), "default panic in batchFn")
}
