package domain_test

import (
	"testing"

	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestCreatePostInput_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   domain.CreatePostInput
		wantErr error
	}{
		{
			name: "success",
			input: domain.CreatePostInput{
				Title:    "default post",
				Content:  "default content",
				AuthorID: "default-author-id",
			},
		},
		{
			name: "empty_title",
			input: domain.CreatePostInput{
				Title:    "",
				Content:  "default content",
				AuthorID: "default-author-id",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "empty_content",
			input: domain.CreatePostInput{
				Title:    "default post",
				Content:  "",
				AuthorID: "default-author-id",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "empty_author_id",
			input: domain.CreatePostInput{
				Title:    "default post",
				Content:  "default content",
				AuthorID: "",
			},
			wantErr: domain.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.input.Validate()

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestPost_AssertCommentsAllowed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		post    domain.Post
		wantErr error
	}{
		{
			name: "comments_enabled",
			post: domain.Post{CommentsDisabled: false},
		},
		{
			name:    "comments_disabled",
			post:    domain.Post{CommentsDisabled: true},
			wantErr: domain.ErrCommentsDisabled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.post.AssertCommentsAllowed()

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
