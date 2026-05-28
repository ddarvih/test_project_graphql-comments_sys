package gqlerr

import (
	"errors"

	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/ddarvih/comments-sys/internal/apperr"
	"github.com/ddarvih/comments-sys/internal/domain"
)

const (
	CodeNotFound         = "NOT_FOUND"
	CodeForbidden        = "FORBIDDEN"
	CodeCommentsDisabled = "COMMENTS_DISABLED"
	CodeBadRequest       = "BAD_REQUEST"
	CodeInternal         = "INTERNAL_ERROR"
)

func GraphQLWrap(err error) error {
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		return newError(apperr.ErrNotFound.Error(), CodeNotFound)
	case errors.Is(err, apperr.ErrForbidden):
		return newError(apperr.ErrForbidden.Error(), CodeForbidden)
	case errors.Is(err, domain.ErrCommentsDisabled):
		return newError(domain.ErrCommentsDisabled.Error(), CodeCommentsDisabled)
	case errors.Is(err, domain.ErrParentPostMismatch):
		return newError(domain.ErrParentPostMismatch.Error(), CodeBadRequest)
	case errors.Is(err, domain.ErrCommentBeatsLengthLimit):
		return newError(domain.ErrCommentBeatsLengthLimit.Error(), CodeBadRequest)
	case errors.Is(err, domain.ErrInvalidInput):
		return newError(domain.ErrInvalidInput.Error(), CodeBadRequest)
	case errors.Is(err, apperr.ErrInvalidPageToken):
		return newError(apperr.ErrInvalidPageToken.Error(), CodeBadRequest)
	default:
		return newError("internal server error", CodeInternal)
	}
}

func newError(msg, code string) *gqlerror.Error {
	return &gqlerror.Error{
		Message:    msg,
		Extensions: map[string]any{"code": code},
	}
}
