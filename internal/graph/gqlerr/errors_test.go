package gqlerr_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/ddarvih/comments-sys/internal/apperr"
	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/graph/gqlerr"
)

func TestGraphQLWrap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		wantCode string
	}{
		{
			name:     "not_found",
			err:      apperr.ErrNotFound,
			wantCode: gqlerr.CodeNotFound,
		},
		{
			name:     "not_found_wrapped",
			err:      fmt.Errorf("(comment GetByID) problem: %w", apperr.ErrNotFound),
			wantCode: gqlerr.CodeNotFound,
		},
		{
			name:     "forbidden",
			err:      apperr.ErrForbidden,
			wantCode: gqlerr.CodeForbidden,
		},
		{
			name:     "comments_disabled",
			err:      domain.ErrCommentsDisabled,
			wantCode: gqlerr.CodeCommentsDisabled,
		},
		{
			name:     "parent_post_mismatch",
			err:      domain.ErrParentPostMismatch,
			wantCode: gqlerr.CodeBadRequest,
		},
		{
			name:     "comment_too_long",
			err:      domain.ErrCommentBeatsLengthLimit,
			wantCode: gqlerr.CodeBadRequest,
		},
		{
			name:     "invalid_input",
			err:      domain.ErrInvalidInput,
			wantCode: gqlerr.CodeBadRequest,
		},
		{
			name:     "invalid_page_token",
			err:      apperr.ErrInvalidPageToken,
			wantCode: gqlerr.CodeBadRequest,
		},
		{
			name:     "unknown_error_becomes_internal",
			err:      fmt.Errorf("default unexpected db error"),
			wantCode: gqlerr.CodeInternal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := gqlerr.GraphQLWrap(tt.err)

			require.NotNil(t, result)
			gqlErr, ok := result.(*gqlerror.Error)
			require.True(t, ok)
			assert.Equal(t, tt.wantCode, gqlErr.Extensions["code"])
		})
	}
}
