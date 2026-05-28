package inmemory

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/ddarvih/comments-sys/internal/apperr"
	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/pagination"
)

const defaultPageSize = 20

type PostRepository struct {
	mu    sync.RWMutex
	posts map[string]domain.Post
}

func NewPostRepository() *PostRepository {
	return &PostRepository{posts: make(map[string]domain.Post)}
}

func (r *PostRepository) Create(_ context.Context, post domain.Post) (*domain.Post, error) {
	post.ID = uuid.New().String()
	post.CreatedAt = time.Now()

	r.mu.Lock()
	r.posts[post.ID] = post
	r.mu.Unlock()
	return &post, nil
}

func (r *PostRepository) GetByID(_ context.Context, id string) (*domain.Post, error) {
	r.mu.RLock()
	post, ok := r.posts[id]
	r.mu.RUnlock()

	if !ok {
		return nil, apperr.ErrNotFound
	}
	return &post, nil
}

func (r *PostRepository) List(_ context.Context, pageToken string, limit int) (domain.PostsPage, error) {
	if limit <= 0 {
		limit = defaultPageSize
	}

	r.mu.RLock()
	all := make([]domain.Post, 0, len(r.posts))
	for _, post := range r.posts {
		all = append(all, post)
	}
	r.mu.RUnlock()

	sort.Slice(all, func(i, j int) bool {
		if all[i].CreatedAt.Equal(all[j].CreatedAt) {
			return all[i].ID < all[j].ID
		}
		return all[i].CreatedAt.Before(all[j].CreatedAt)
	})

	if pageToken != "" {
		afterTime, afterID, err := pagination.ParseToken(pageToken)
		if err != nil {
			return domain.PostsPage{}, err
		}
		filtered := all[:0]
		for _, post := range all {
			after := post.CreatedAt.After(afterTime) ||
				(post.CreatedAt.Equal(afterTime) && post.ID > afterID)
			if after {
				filtered = append(filtered, post)
			}
		}
		all = filtered
	}

	hasNextPage := len(all) > limit
	if hasNextPage {
		all = all[:limit]
	}

	var nextToken *string
	if hasNextPage && len(all) > 0 {
		last := all[len(all)-1]
		t := pagination.NewToken(last.CreatedAt, last.ID)
		nextToken = &t
	}

	return domain.PostsPage{Items: all, NextToken: nextToken}, nil
}

func (r *PostRepository) SetCommentsDisabled(_ context.Context, postID string, disabled bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	post, ok := r.posts[postID]
	if !ok {
		return apperr.ErrNotFound
	}
	post.CommentsDisabled = disabled
	r.posts[postID] = post
	return nil
}
