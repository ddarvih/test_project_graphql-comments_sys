package domain_test

import (
	"strings"
	"testing"

	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestCreateCommentInput_Validate(t *testing.T) {
	t.Parallel()

	validParentID := "default-parent-id"
	emptyParentID := ""

	tests := []struct {
		name        string
		input       domain.CreateCommentInput
		wantErr     error
		wantErrPart string
	}{
		{
			name: "success_no_parent",
			input: domain.CreateCommentInput{
				PostID:   "default post",
				AuthorID: "default-author-id",
				Content:  "hello",
			},
		},
		{
			name: "success_with_parent",
			input: domain.CreateCommentInput{
				PostID:   "default post",
				ParentID: &validParentID,
				AuthorID: "default-author-id",
				Content:  "hello",
			},
		},
		{
			name: "success_content_at_limit",
			input: domain.CreateCommentInput{
				PostID:   "default post",
				AuthorID: "default-author-id",
				Content:  strings.Repeat("a", domain.CommentLengthLimit),
			},
		},
		{
			name: "empty_post_id",
			input: domain.CreateCommentInput{
				PostID:   "",
				AuthorID: "default-author-id",
				Content:  "hello",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "empty_author_id",
			input: domain.CreateCommentInput{
				PostID:   "default post",
				AuthorID: "",
				Content:  "hello",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "empty_content",
			input: domain.CreateCommentInput{
				PostID:   "default post",
				AuthorID: "default-author-id",
				Content:  "",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "parent_id_is_empty_string",
			input: domain.CreateCommentInput{
				PostID:   "default post",
				ParentID: &emptyParentID,
				AuthorID: "default-author-id",
				Content:  "hello",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "content_exceeds_limit",
			input: domain.CreateCommentInput{
				PostID:   "default post",
				AuthorID: "default-author-id",
				Content:  strings.Repeat("a", domain.CommentLengthLimit+1),
			},
			wantErr: domain.ErrCommentBeatsLengthLimit,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.input.Validate()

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
