package controller

import (
	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/graph/model"
)

const maxPageSize = 100

func derefToken(t *string) string {
	if t == nil {
		return ""
	}
	return *t
}

func derefLimit(l *int, defaultVal int) int {
	if l == nil || *l <= 0 {
		return defaultVal
	}
	if *l > maxPageSize {
		return maxPageSize
	}
	return *l
}

func toGQLPost(p *domain.Post) *model.Post {
	return &model.Post{
		ID:               p.ID,
		Title:            p.Title,
		Content:          p.Content,
		AuthorID:         p.AuthorID,
		CommentsDisabled: p.CommentsDisabled,
		CreatedAt:        p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func toGQLComment(comment *domain.Comment) *model.Comment {
	return &model.Comment{
		ID:        comment.ID,
		PostID:    comment.PostID,
		ParentID:  comment.ParentID,
		AuthorID:  comment.AuthorID,
		Content:   comment.Content,
		Depth:     comment.Depth,
		CreatedAt: comment.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func toGQLPostPage(p domain.PostsPage) *model.PostPage {
	items := make([]*model.Post, len(p.Items))
	for i := range p.Items {
		items[i] = toGQLPost(&p.Items[i])
	}
	return &model.PostPage{
		Items:       items,
		NextToken:   p.NextToken,
		HasNextPage: p.NextToken != nil,
	}
}

func toGQLCommentPage(cp domain.CommentsPage) *model.CommentPage {
	items := make([]*model.Comment, len(cp.CommentItems))
	for i := range cp.CommentItems {
		items[i] = toGQLComment(&cp.CommentItems[i])
	}
	return &model.CommentPage{
		Items:       items,
		NextToken:   cp.NextToken,
		HasNextPage: cp.NextToken != nil,
	}
}
