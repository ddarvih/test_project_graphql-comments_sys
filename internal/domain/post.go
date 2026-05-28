package domain

import (
	"errors"
	"time"
)

var ErrCommentsDisabled = errors.New("comments are disabled for this post")

type Post struct {
	ID               string
	Title            string
	Content          string
	AuthorID         string
	CommentsDisabled bool
	CreatedAt        time.Time
}

func (p *Post) AssertCommentsAllowed() error {
	if p.CommentsDisabled {
		return ErrCommentsDisabled
	}
	return nil
}

type PostsPage struct {
	Items     []Post
	NextToken *string
}

type CreatePostInput struct {
	Title    string
	Content  string
	AuthorID string
}

func (i CreatePostInput) Validate() error {
	if i.Title == "" || i.Content == "" || i.AuthorID == "" {
		return ErrInvalidInput
	}
	return nil
}
