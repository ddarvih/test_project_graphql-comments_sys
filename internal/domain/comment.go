package domain

import (
	"errors"
	"fmt"
	"time"
)

const CommentLengthLimit = 2000

var (
	ErrCommentBeatsLengthLimit = fmt.Errorf("problem - allowed max comment length: %d", CommentLengthLimit)
	ErrParentPostMismatch      = errors.New("problem - parent comment belongs to a different post")
)

type Comment struct {
	ID        string
	PostID    string
	ParentID  *string
	AuthorID  string
	Content   string
	Path      string
	Depth     int
	CreatedAt time.Time
}

type CommentsPage struct {
	CommentItems []Comment
	NextToken    *string
}

type CreateCommentInput struct {
	PostID   string
	ParentID *string
	AuthorID string
	Content  string
}

func (i CreateCommentInput) Validate() error {
	if i.PostID == "" || i.AuthorID == "" || i.Content == "" {
		return ErrInvalidInput
	}
	if i.ParentID != nil && *i.ParentID == "" {
		return ErrInvalidInput
	}
	if len(i.Content) > CommentLengthLimit {
		return ErrCommentBeatsLengthLimit
	}
	return nil
}
