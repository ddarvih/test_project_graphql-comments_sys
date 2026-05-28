package post_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/ddarvih/comments-sys/internal/apperr"
	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/usecase/post"
	"github.com/ddarvih/comments-sys/internal/usecase/post/mocks"
)

type postTestEnv struct {
	uc   *post.Usecase
	repo *mocks.MockRepository
}

func newPostTestEnv(t *testing.T) *postTestEnv {
	t.Helper()
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockRepository(ctrl)
	uc := post.New(repo)
	return &postTestEnv{uc: uc, repo: repo}
}

func TestPostUsecase_Create(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	tests := []struct {
		name        string
		input       domain.CreatePostInput
		setup       func(f *postTestEnv)
		wantErr     error
		wantErrPart string
	}{
		{
			name: "success",
			input: domain.CreatePostInput{
				Title:    "default title",
				Content:  "default content",
				AuthorID: "default-author-id",
			},
			setup: func(f *postTestEnv) {
				f.repo.EXPECT().Create(ctx, gomock.Any()).Return(
					&domain.Post{ID: "default-post-id"}, nil,
				)
			},
		},
		{
			name: "empty_title",
			input: domain.CreatePostInput{
				Title:    "",
				Content:  "default content",
				AuthorID: "default-author-id",
			},
			setup:   func(f *postTestEnv) {},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "empty_author_id",
			input: domain.CreatePostInput{
				Title:    "default title",
				Content:  "default content",
				AuthorID: "",
			},
			setup:   func(f *postTestEnv) {},
			wantErr: domain.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newPostTestEnv(t)
			tt.setup(f)

			_, err := f.uc.Create(ctx, tt.input)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else if tt.wantErrPart != "" {
				assert.ErrorContains(t, err, tt.wantErrPart)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestPostUsecase_DisableComments(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	defaultPost := &domain.Post{
		ID:               "default-post-id",
		AuthorID:         "default-author-id",
		CommentsDisabled: false,
	}

	tests := []struct {
		name        string
		postID      string
		authorID    string
		setup       func(f *postTestEnv)
		wantErr     error
		wantErrPart string
		check       func(t *testing.T, got *domain.Post)
	}{
		{
			name:     "success",
			postID:   "default-post-id",
			authorID: "default-author-id",
			setup: func(f *postTestEnv) {
				f.repo.EXPECT().GetByID(ctx, "default-post-id").Return(defaultPost, nil)
				f.repo.EXPECT().SetCommentsDisabled(ctx, "default-post-id", true).Return(nil)
			},
			check: func(t *testing.T, got *domain.Post) {
				t.Helper()
				assert.True(t, got.CommentsDisabled)
			},
		},
		{
			name:     "post_not_found",
			postID:   "default-post-id",
			authorID: "default-author-id",
			setup: func(f *postTestEnv) {
				f.repo.EXPECT().GetByID(ctx, "default-post-id").Return(nil, apperr.ErrNotFound)
			},
			wantErr: apperr.ErrNotFound,
		},
		{
			name:     "not_the_author",
			postID:   "default-post-id",
			authorID: "default-other-author-id",
			setup: func(f *postTestEnv) {
				f.repo.EXPECT().GetByID(ctx, "default-post-id").Return(defaultPost, nil)
			},
			wantErr: apperr.ErrForbidden,
		},
		{
			name:     "repo_set_error",
			postID:   "default-post-id",
			authorID: "default-author-id",
			setup: func(f *postTestEnv) {
				f.repo.EXPECT().GetByID(ctx, "default-post-id").Return(defaultPost, nil)
				f.repo.EXPECT().SetCommentsDisabled(ctx, "default-post-id", true).Return(apperr.ErrNotFound)
			},
			wantErr: apperr.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newPostTestEnv(t)
			tt.setup(f)

			got, err := f.uc.DisableComments(ctx, tt.postID, tt.authorID)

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
