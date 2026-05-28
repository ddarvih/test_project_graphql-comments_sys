package controller

import (
	"context"

	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/pubsub"
)

type PostUsecase interface {
	Create(ctx context.Context, input domain.CreatePostInput) (*domain.Post, error)
	GetByID(ctx context.Context, id string) (*domain.Post, error)
	List(ctx context.Context, pageToken string, limit int) (domain.PostsPage, error)
	DisableComments(ctx context.Context, postID string, authorID string) (*domain.Post, error)
}

type CommentUsecase interface {
	Create(ctx context.Context, input domain.CreateCommentInput) (*domain.Comment, error)
	GetByID(ctx context.Context, id string) (*domain.Comment, error)
	ListByPostID(ctx context.Context, postID string, pageToken string, limit int) (domain.CommentsPage, error)
	ListReplies(ctx context.Context, parentID string, pageToken string, limit int) (domain.CommentsPage, error)
	ListRepliesBatch(ctx context.Context, parentIDs []string, limit int) (map[string]domain.CommentsPage, error)
}

type Resolver struct {
	postUC    PostUsecase
	commentUC CommentUsecase
	pubsub    *pubsub.PubSub
}

func New(postUC PostUsecase, commentUC CommentUsecase, ps *pubsub.PubSub) *Resolver {
	return &Resolver{postUC: postUC, commentUC: commentUC, pubsub: ps}
}
