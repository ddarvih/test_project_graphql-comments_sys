package inmemory_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ddarvih/comments-sys/internal/apperr"
	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/repository/inmemory"
)

func makePost() domain.Post {
	return domain.Post{
		Title:    "default title",
		Content:  "default content",
		AuthorID: "default-author-id",
	}
}

func mustCreatePost(t *testing.T, r *inmemory.PostRepository, p domain.Post) domain.Post {
	t.Helper()
	got, err := r.Create(context.Background(), p)
	require.NoError(t, err)
	return *got
}

func TestPostRepository_GetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		r := inmemory.NewPostRepository()
		created := mustCreatePost(t, r, makePost())

		got, err := r.GetByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, created.ID, got.ID)
		assert.Equal(t, created.Title, got.Title)
	})

	t.Run("not_found", func(t *testing.T) {
		t.Parallel()
		r := inmemory.NewPostRepository()

		_, err := r.GetByID(ctx, "default-nonexistent-id")
		assert.ErrorIs(t, err, apperr.ErrNotFound)
	})
}

func TestPostRepository_List_Pagination(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	r := inmemory.NewPostRepository()

	mustCreatePost(t, r, makePost())
	mustCreatePost(t, r, makePost())
	mustCreatePost(t, r, makePost())

	page1, err := r.List(ctx, "", 2)
	require.NoError(t, err)
	require.Len(t, page1.Items, 2)
	require.NotNil(t, page1.NextToken, "next page token problem: token missing")

	page2, err := r.List(ctx, *page1.NextToken, 2)
	require.NoError(t, err)
	require.Len(t, page2.Items, 1)
	assert.Nil(t, page2.NextToken, "last page token problem: unexpected token present")

	ids1 := map[string]struct{}{page1.Items[0].ID: {}, page1.Items[1].ID: {}}
	_, overlap := ids1[page2.Items[0].ID]
	assert.False(t, overlap, "pages must not contain duplicate items")
}

func TestPostRepository_SetCommentsDisabled(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		r := inmemory.NewPostRepository()
		created := mustCreatePost(t, r, makePost())

		err := r.SetCommentsDisabled(ctx, created.ID, true)
		require.NoError(t, err)

		got, err := r.GetByID(ctx, created.ID)
		require.NoError(t, err)
		assert.True(t, got.CommentsDisabled)
	})

	t.Run("not_found", func(t *testing.T) {
		t.Parallel()
		r := inmemory.NewPostRepository()

		err := r.SetCommentsDisabled(ctx, "default-nonexistent-id", true)
		assert.ErrorIs(t, err, apperr.ErrNotFound)
	})
}
