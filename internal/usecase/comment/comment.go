package comment

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/pubsub"
)

//go:generate go run go.uber.org/mock/mockgen -destination=mocks/mock_post_repo.go -package=mocks . PostRepository
type PostRepository interface {
	GetByID(ctx context.Context, id string) (*domain.Post, error)
}

//go:generate go run go.uber.org/mock/mockgen -destination=mocks/mock_repo.go -package=mocks . Repository
type Repository interface {
	Create(ctx context.Context, comment domain.Comment) (*domain.Comment, error)
	GetByID(ctx context.Context, id string) (*domain.Comment, error)
	ListByPostID(ctx context.Context, postID string, pageToken string, limit int) (domain.CommentsPage, error)
	ListReplies(ctx context.Context, parentID string, pageToken string, limit int) (domain.CommentsPage, error)
	ListRepliesBatch(ctx context.Context, parentIDs []string, limit int) (map[string]domain.CommentsPage, error)
}

type Usecase struct {
	repo     Repository
	postRepo PostRepository
	pubsub   *pubsub.PubSub
}

func New(repo Repository, postRepo PostRepository, ps *pubsub.PubSub) *Usecase {
	return &Usecase{repo: repo, postRepo: postRepo, pubsub: ps}
}

func (uc *Usecase) Create(ctx context.Context, input domain.CreateCommentInput) (*domain.Comment, error) {
	if err := input.Validate(); err != nil {
		return nil, fmt.Errorf("(comment Create) problem: %w", err)
	}

	post, err := uc.postRepo.GetByID(ctx, input.PostID)
	if err != nil {
		return nil, err
	}
	if err = post.AssertCommentsAllowed(); err != nil {
		return nil, fmt.Errorf("(comment Create) problem: %w", err)
	}

	id := uuid.New().String()
	comment := domain.Comment{
		ID:       id,
		PostID:   input.PostID,
		ParentID: input.ParentID,
		AuthorID: input.AuthorID,
		Content:  input.Content,
	}

	if input.ParentID != nil {
		parent, err := uc.repo.GetByID(ctx, *input.ParentID)
		if err != nil {
			return nil, fmt.Errorf("(comment Create) problem - parent: %w", err)
		}
		if parent.PostID != input.PostID {
			return nil, fmt.Errorf("(comment Create) problem: %w", domain.ErrParentPostMismatch)
		}
		comment.Path = parent.Path + "." + id
		comment.Depth = parent.Depth + 1
	} else {
		comment.Path = id
		comment.Depth = 0
	}

	created, err := uc.repo.Create(ctx, comment)
	if err != nil {
		return nil, err
	}

	uc.pubsub.Publish(created.PostID, *created)
	return created, nil
}

func (uc *Usecase) GetByID(ctx context.Context, id string) (*domain.Comment, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *Usecase) ListByPostID(ctx context.Context, postID string, pageToken string, limit int) (domain.CommentsPage, error) {
	return uc.repo.ListByPostID(ctx, postID, pageToken, limit)
}

func (uc *Usecase) ListReplies(ctx context.Context, parentID string, pageToken string, limit int) (domain.CommentsPage, error) {
	return uc.repo.ListReplies(ctx, parentID, pageToken, limit)
}

func (uc *Usecase) ListRepliesBatch(ctx context.Context, parentIDs []string, limit int) (map[string]domain.CommentsPage, error) {
	return uc.repo.ListRepliesBatch(ctx, parentIDs, limit)
}
