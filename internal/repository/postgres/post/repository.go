package post

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ddarvih/comments-sys/internal/apperr"
	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/pagination"
	db "github.com/ddarvih/comments-sys/internal/repository/postgres/post/sqlc"
)

const defaultLimit = 20

type Repository struct {
	q *db.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{q: db.New(pool)}
}

func (r *Repository) Create(ctx context.Context, post domain.Post) (*domain.Post, error) {
	row, err := r.q.CreatePost(ctx, db.CreatePostParams{
		Title:    post.Title,
		Content:  post.Content,
		AuthorID: post.AuthorID,
	})
	if err != nil {
		return nil, fmt.Errorf("(post Create) problem: %w", err)
	}
	return fromDB(row), nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*domain.Post, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	row, err := r.q.GetPostByID(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("(post GetByID) problem: %w", err)
	}
	return fromDB(row), nil
}

func (r *Repository) List(ctx context.Context, pageToken string, limit int) (domain.PostsPage, error) {
	if limit <= 0 {
		limit = defaultLimit
	}

	var (
		rows []db.Post
		err  error
	)

	if pageToken == "" {
		rows, err = r.q.ListPostsFromStart(ctx, int32(limit+1))
	} else {
		afterTime, afterID, decErr := pagination.ParseToken(pageToken)
		if decErr != nil {
			return domain.PostsPage{}, decErr
		}
		afterUID, parseErr := uuid.Parse(afterID)
		if parseErr != nil {
			return domain.PostsPage{}, apperr.ErrInvalidPageToken
		}
		rows, err = r.q.ListPosts(ctx, db.ListPostsParams{
			CreatedAt: afterTime,
			ID:        afterUID,
			Limit:     int32(limit + 1),
		})
	}
	if err != nil {
		return domain.PostsPage{}, fmt.Errorf("(post List) problem: %w", err)
	}

	return buildPage(rows, limit), nil
}

func (r *Repository) SetCommentsDisabled(ctx context.Context, postID string, disabled bool) error {
	uid, err := uuid.Parse(postID)
	if err != nil {
		return apperr.ErrNotFound
	}

	if err = r.q.SetCommentsDisabled(ctx, db.SetCommentsDisabledParams{
		ID:               uid,
		CommentsDisabled: disabled,
	}); err != nil {
		return fmt.Errorf("(post SetCommentsDisabled) problem: %w", err)
	}
	return nil
}

func fromDB(post db.Post) *domain.Post {
	return &domain.Post{
		ID:               post.ID.String(),
		Title:            post.Title,
		Content:          post.Content,
		AuthorID:         post.AuthorID,
		CommentsDisabled: post.CommentsDisabled,
		CreatedAt:        post.CreatedAt,
	}
}

func buildPage(rows []db.Post, limit int) domain.PostsPage {
	hasNextPage := len(rows) > limit
	if hasNextPage {
		rows = rows[:limit]
	}

	items := make([]domain.Post, len(rows))
	for i, r := range rows {
		items[i] = *fromDB(r)
	}

	var nextToken *string
	if hasNextPage && len(items) > 0 {
		last := items[len(items)-1]
		t := pagination.NewToken(last.CreatedAt, last.ID)
		nextToken = &t
	}

	return domain.PostsPage{Items: items, NextToken: nextToken}
}
