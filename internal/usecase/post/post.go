package post

import (
	"context"
	"fmt"

	"github.com/ddarvih/comments-sys/internal/apperr"
	"github.com/ddarvih/comments-sys/internal/domain"
)

//go:generate go run go.uber.org/mock/mockgen -destination=mocks/mock_repo.go -package=mocks . Repository
type Repository interface {
	Create(ctx context.Context, p domain.Post) (*domain.Post, error)
	GetByID(ctx context.Context, id string) (*domain.Post, error)
	List(ctx context.Context, pageToken string, limit int) (domain.PostsPage, error)
	SetCommentsDisabled(ctx context.Context, postID string, disabled bool) error
}

type Usecase struct {
	repo Repository
}

func New(repo Repository) *Usecase {
	return &Usecase{repo: repo}
}

func (uc *Usecase) Create(ctx context.Context, input domain.CreatePostInput) (*domain.Post, error) {
	if err := input.Validate(); err != nil {
		return nil, fmt.Errorf("(post Create) problem: %w", err)
	}
	return uc.repo.Create(ctx, domain.Post{
		Title:    input.Title,
		Content:  input.Content,
		AuthorID: input.AuthorID,
	})
}

func (uc *Usecase) GetByID(ctx context.Context, id string) (*domain.Post, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *Usecase) List(ctx context.Context, pageToken string, limit int) (domain.PostsPage, error) {
	return uc.repo.List(ctx, pageToken, limit)
}

func (uc *Usecase) DisableComments(ctx context.Context, postID string, authorID string) (*domain.Post, error) {
	p, err := uc.repo.GetByID(ctx, postID)
	if err != nil {
		return nil, err
	}

	if p.AuthorID != authorID {
		return nil, fmt.Errorf("(post DisableComments) problem: %w", apperr.ErrForbidden)
	}

	if err = uc.repo.SetCommentsDisabled(ctx, postID, true); err != nil {
		return nil, err
	}

	p.CommentsDisabled = true
	return p, nil
}
