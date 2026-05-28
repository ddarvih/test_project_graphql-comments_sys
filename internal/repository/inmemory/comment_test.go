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

func makeComment(id, postID string, parentID *string) domain.Comment {
	return domain.Comment{
		ID:       id,
		PostID:   postID,
		ParentID: parentID,
		AuthorID: "default-author-id",
		Content:  "default content",
	}
}

func mustCreate(t *testing.T, r *inmemory.CommentRepository, c domain.Comment) domain.Comment {
	t.Helper()
	got, err := r.Create(context.Background(), c)
	require.NoError(t, err)
	return *got
}

func TestCommentRepository_GetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		r := inmemory.NewCommentRepository()
		created := mustCreate(t, r, makeComment("default-id", "default-post-id", nil))

		got, err := r.GetByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, created.ID, got.ID)
	})

	t.Run("not_found", func(t *testing.T) {
		t.Parallel()
		r := inmemory.NewCommentRepository()

		_, err := r.GetByID(ctx, "default-nonexistent-id")
		assert.ErrorIs(t, err, apperr.ErrNotFound)
	})
}

func TestCommentRepository_ListByPostID_FiltersCorrectly(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	r := inmemory.NewCommentRepository()
	parentID := "default-parent-id"
	mustCreate(t, r, makeComment(parentID, "default-post-id", nil))
	mustCreate(t, r, makeComment("default-reply-id", "default-post-id", &parentID))
	mustCreate(t, r, makeComment("default-other-post-comment-id", "default-other-post-id", nil))

	page, err := r.ListByPostID(ctx, "default-post-id", "", 10)
	require.NoError(t, err)
	require.Len(t, page.CommentItems, 1)
	assert.Equal(t, parentID, page.CommentItems[0].ID)
}

func TestCommentRepository_ListByPostID_Pagination(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	r := inmemory.NewCommentRepository()

	mustCreate(t, r, makeComment("aaa", "default-post-id", nil))
	mustCreate(t, r, makeComment("bbb", "default-post-id", nil))
	mustCreate(t, r, makeComment("ccc", "default-post-id", nil))

	page1, err := r.ListByPostID(ctx, "default-post-id", "", 2)
	require.NoError(t, err)
	require.Len(t, page1.CommentItems, 2)
	require.NotNil(t, page1.NextToken, "next page token problem: token missing")
	assert.Equal(t, "aaa", page1.CommentItems[0].ID)
	assert.Equal(t, "bbb", page1.CommentItems[1].ID)

	page2, err := r.ListByPostID(ctx, "default-post-id", *page1.NextToken, 2)
	require.NoError(t, err)
	require.Len(t, page2.CommentItems, 1)
	assert.Equal(t, "ccc", page2.CommentItems[0].ID)
	assert.Nil(t, page2.NextToken, "last page token problem: unexpected token present")
}

func TestCommentRepository_ListRepliesBatch(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("groups_by_parent", func(t *testing.T) {
		t.Parallel()
		r := inmemory.NewCommentRepository()

		p1 := "default-parent-1"
		p2 := "default-parent-2"
		mustCreate(t, r, makeComment(p1, "default-post-id", nil))
		mustCreate(t, r, makeComment(p2, "default-post-id", nil))

		mustCreate(t, r, makeComment("default-reply-1a", "default-post-id", &p1))
		mustCreate(t, r, makeComment("default-reply-1b", "default-post-id", &p1))
		mustCreate(t, r, makeComment("default-reply-2a", "default-post-id", &p2))

		result, err := r.ListRepliesBatch(ctx, []string{p1, p2}, 10)
		require.NoError(t, err)

		assert.Len(t, result[p1].CommentItems, 2)
		assert.Len(t, result[p2].CommentItems, 1)
	})

	t.Run("limit_applied_per_group", func(t *testing.T) {
		t.Parallel()
		r := inmemory.NewCommentRepository()

		p1 := "default-parent-1"
		mustCreate(t, r, makeComment(p1, "default-post-id", nil))
		mustCreate(t, r, makeComment("default-reply-aaa", "default-post-id", &p1))
		mustCreate(t, r, makeComment("default-reply-bbb", "default-post-id", &p1))
		mustCreate(t, r, makeComment("default-reply-ccc", "default-post-id", &p1))

		result, err := r.ListRepliesBatch(ctx, []string{p1}, 2)
		require.NoError(t, err)

		page := result[p1]
		assert.Len(t, page.CommentItems, 2)
		assert.NotNil(t, page.NextToken, "limit problem: next token missing when replies exceed limit")
	})

	t.Run("empty_result_for_parent_without_replies", func(t *testing.T) {
		t.Parallel()
		r := inmemory.NewCommentRepository()

		p1 := "default-parent-no-replies"
		result, err := r.ListRepliesBatch(ctx, []string{p1}, 10)
		require.NoError(t, err)

		page := result[p1]
		assert.Empty(t, page.CommentItems)
		assert.Nil(t, page.NextToken)
	})
}
