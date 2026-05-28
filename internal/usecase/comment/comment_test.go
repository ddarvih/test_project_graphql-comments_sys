package comment_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/ddarvih/comments-sys/internal/apperr"
	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/pubsub"
	"github.com/ddarvih/comments-sys/internal/usecase/comment"
	"github.com/ddarvih/comments-sys/internal/usecase/comment/mocks"
)

type commentTestEnv struct {
	uc       *comment.Usecase
	repo     *mocks.MockRepository
	postRepo *mocks.MockPostRepository
}

func newCommentTestEnv(t *testing.T) *commentTestEnv {
	t.Helper()
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockRepository(ctrl)
	postRepo := mocks.NewMockPostRepository(ctrl)
	ps := pubsub.New()
	uc := comment.New(repo, postRepo, ps)
	return &commentTestEnv{uc: uc, repo: repo, postRepo: postRepo}
}

func TestCommentUsecase_Create(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	defaultPost := &domain.Post{ID: "default-post-id", CommentsDisabled: false}
	defaultParentID := "default-parent-id"
	defaultParent := &domain.Comment{
		ID:     defaultParentID,
		PostID: "default-post-id",
		Path:   defaultParentID,
		Depth:  0,
	}

	tests := []struct {
		name        string
		input       domain.CreateCommentInput
		setup       func(f *commentTestEnv)
		wantErr     error
		wantErrPart string
		check       func(t *testing.T, got *domain.Comment)
	}{
		{
			name: "success_top_level",
			input: domain.CreateCommentInput{
				PostID:   "default-post-id",
				AuthorID: "default-author-id",
				Content:  "default content",
			},
			setup: func(f *commentTestEnv) {
				f.postRepo.EXPECT().GetByID(ctx, "default-post-id").Return(defaultPost, nil)
				f.repo.EXPECT().Create(ctx, gomock.Any()).DoAndReturn(
					func(_ context.Context, c domain.Comment) (*domain.Comment, error) {
						return &c, nil
					},
				)
			},
			check: func(t *testing.T, got *domain.Comment) {
				t.Helper()
				assert.Equal(t, 0, got.Depth)
				assert.Equal(t, got.ID, got.Path)
				assert.Nil(t, got.ParentID)
			},
		},
		{
			name: "success_reply",
			input: domain.CreateCommentInput{
				PostID:   "default-post-id",
				ParentID: &defaultParentID,
				AuthorID: "default-author-id",
				Content:  "default reply content",
			},
			setup: func(f *commentTestEnv) {
				f.postRepo.EXPECT().GetByID(ctx, "default-post-id").Return(defaultPost, nil)
				f.repo.EXPECT().GetByID(ctx, defaultParentID).Return(defaultParent, nil)
				f.repo.EXPECT().Create(ctx, gomock.Any()).DoAndReturn(
					func(_ context.Context, c domain.Comment) (*domain.Comment, error) {
						return &c, nil
					},
				)
			},
			check: func(t *testing.T, got *domain.Comment) {
				t.Helper()
				assert.Equal(t, 1, got.Depth)
				assert.Equal(t, defaultParentID+"."+got.ID, got.Path)
			},
		},
		{
			name: "invalid_input_empty_content",
			input: domain.CreateCommentInput{
				PostID:   "default-post-id",
				AuthorID: "default-author-id",
				Content:  "",
			},
			setup:   func(f *commentTestEnv) {},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "post_not_found",
			input: domain.CreateCommentInput{
				PostID:   "default-post-id",
				AuthorID: "default-author-id",
				Content:  "default content",
			},
			setup: func(f *commentTestEnv) {
				f.postRepo.EXPECT().GetByID(ctx, "default-post-id").Return(nil, apperr.ErrNotFound)
			},
			wantErr: apperr.ErrNotFound,
		},
		{
			name: "comments_disabled",
			input: domain.CreateCommentInput{
				PostID:   "default-post-id",
				AuthorID: "default-author-id",
				Content:  "default content",
			},
			setup: func(f *commentTestEnv) {
				f.postRepo.EXPECT().GetByID(ctx, "default-post-id").Return(
					&domain.Post{ID: "default-post-id", CommentsDisabled: true}, nil,
				)
			},
			wantErr: domain.ErrCommentsDisabled,
		},
		{
			name: "parent_not_found",
			input: domain.CreateCommentInput{
				PostID:   "default-post-id",
				ParentID: &defaultParentID,
				AuthorID: "default-author-id",
				Content:  "default content",
			},
			setup: func(f *commentTestEnv) {
				f.postRepo.EXPECT().GetByID(ctx, "default-post-id").Return(defaultPost, nil)
				f.repo.EXPECT().GetByID(ctx, defaultParentID).Return(nil, apperr.ErrNotFound)
			},
			wantErr: apperr.ErrNotFound,
		},
		{
			name: "parent_belongs_to_different_post",
			input: domain.CreateCommentInput{
				PostID:   "default-post-id",
				ParentID: &defaultParentID,
				AuthorID: "default-author-id",
				Content:  "default content",
			},
			setup: func(f *commentTestEnv) {
				f.postRepo.EXPECT().GetByID(ctx, "default-post-id").Return(defaultPost, nil)
				f.repo.EXPECT().GetByID(ctx, defaultParentID).Return(
					&domain.Comment{ID: defaultParentID, PostID: "other-post-id"},
					nil,
				)
			},
			wantErr: domain.ErrParentPostMismatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newCommentTestEnv(t)
			tt.setup(f)

			got, err := f.uc.Create(ctx, tt.input)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else if tt.wantErrPart != "" {
				assert.ErrorContains(t, err, tt.wantErrPart)
			} else {
				require.NoError(t, err)
				if tt.check != nil {
					tt.check(t, got)
				}
			}
		})
	}
}

func TestCommentUsecase_GetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	tests := []struct {
		name    string
		id      string
		setup   func(f *commentTestEnv)
		wantErr error
	}{
		{
			name: "success",
			id:   "default-comment-id",
			setup: func(f *commentTestEnv) {
				f.repo.EXPECT().GetByID(ctx, "default-comment-id").Return(
					&domain.Comment{ID: "default-comment-id"}, nil,
				)
			},
		},
		{
			name: "not_found",
			id:   "default-comment-id",
			setup: func(f *commentTestEnv) {
				f.repo.EXPECT().GetByID(ctx, "default-comment-id").Return(nil, apperr.ErrNotFound)
			},
			wantErr: apperr.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newCommentTestEnv(t)
			tt.setup(f)

			_, err := f.uc.GetByID(ctx, tt.id)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCommentUsecase_ListByPostID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	tests := []struct {
		name       string
		postID     string
		pageToken  string
		limit      int
		setup      func(f *commentTestEnv)
		wantErr    error
	}{
		{
			name:      "success",
			postID:    "default-post-id",
			pageToken: "",
			limit:     10,
			setup: func(f *commentTestEnv) {
				f.repo.EXPECT().ListByPostID(ctx, "default-post-id", "", 10).Return(
					domain.CommentsPage{CommentItems: []domain.Comment{{ID: "default-comment-id"}}}, nil,
				)
			},
		},
		{
			name:      "repo_error",
			postID:    "default-post-id",
			pageToken: "",
			limit:     10,
			setup: func(f *commentTestEnv) {
				f.repo.EXPECT().ListByPostID(ctx, "default-post-id", "", 10).Return(
					domain.CommentsPage{}, apperr.ErrNotFound,
				)
			},
			wantErr: apperr.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newCommentTestEnv(t)
			tt.setup(f)

			_, err := f.uc.ListByPostID(ctx, tt.postID, tt.pageToken, tt.limit)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
