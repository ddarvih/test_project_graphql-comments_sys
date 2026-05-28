package inmemory

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/ddarvih/comments-sys/internal/apperr"
	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/pagination"
)

type CommentRepository struct {
	mu       sync.RWMutex
	comments map[string]domain.Comment
}

func NewCommentRepository() *CommentRepository {
	return &CommentRepository{comments: make(map[string]domain.Comment)}
}

func (r *CommentRepository) Create(_ context.Context, comment domain.Comment) (*domain.Comment, error) {
	comment.CreatedAt = time.Now()
	r.mu.Lock()
	r.comments[comment.ID] = comment
	r.mu.Unlock()
	return &comment, nil
}

func (r *CommentRepository) GetByID(_ context.Context, id string) (*domain.Comment, error) {
	r.mu.RLock()
	comment, ok := r.comments[id]
	r.mu.RUnlock()
	if !ok {
		return nil, apperr.ErrNotFound
	}
	return &comment, nil
}

func (r *CommentRepository) ListByPostID(ctx context.Context, postID string, pageToken string, limit int) (domain.CommentsPage, error) {
	return r.listPage(func(comment domain.Comment) bool {
		return comment.PostID == postID && comment.ParentID == nil
	}, pageToken, limit)
}

func (r *CommentRepository) ListReplies(ctx context.Context, parentID string, pageToken string, limit int) (domain.CommentsPage, error) {
	return r.listPage(func(comment domain.Comment) bool {
		return comment.ParentID != nil && *comment.ParentID == parentID
	}, pageToken, limit)
}

func (r *CommentRepository) ListRepliesBatch(_ context.Context, parentIDs []string, limit int) (map[string]domain.CommentsPage, error) {
	if limit <= 0 {
		limit = defaultPageSize
	}

	pidSet := make(map[string]struct{}, len(parentIDs))
	for _, pid := range parentIDs {
		pidSet[pid] = struct{}{}
	}

	r.mu.RLock()
	groups := make(map[string][]domain.Comment, len(parentIDs))
	for _, comment := range r.comments {
		if comment.ParentID != nil {
			if _, ok := pidSet[*comment.ParentID]; ok {
				groups[*comment.ParentID] = append(groups[*comment.ParentID], comment)
			}
		}
	}
	r.mu.RUnlock()

	result := make(map[string]domain.CommentsPage, len(parentIDs))
	for _, pid := range parentIDs {
		items := groups[pid]
		sort.Slice(items, func(i, j int) bool {
			if items[i].CreatedAt.Equal(items[j].CreatedAt) {
				return items[i].ID < items[j].ID
			}
			return items[i].CreatedAt.Before(items[j].CreatedAt)
		})
		hasNextPage := len(items) > limit
		if hasNextPage {
			items = items[:limit]
		}
		var nextToken *string
		if hasNextPage && len(items) > 0 {
			last := items[len(items)-1]
			t := pagination.NewToken(last.CreatedAt, last.ID)
			nextToken = &t
		}
		result[pid] = domain.CommentsPage{CommentItems: items, NextToken: nextToken}
	}
	return result, nil
}

func (r *CommentRepository) listPage(filter func(domain.Comment) bool, pageToken string, limit int) (domain.CommentsPage, error) {
	if limit <= 0 {
		limit = defaultPageSize
	}

	r.mu.RLock()
	var commentItems []domain.Comment
	for _, comment := range r.comments {
		if filter(comment) {
			commentItems = append(commentItems, comment)
		}
	}
	r.mu.RUnlock()

	sort.Slice(commentItems, func(i, j int) bool {
		if commentItems[i].CreatedAt.Equal(commentItems[j].CreatedAt) {
			return commentItems[i].ID < commentItems[j].ID
		}
		return commentItems[i].CreatedAt.Before(commentItems[j].CreatedAt)
	})

	if pageToken != "" {
		afterTime, afterID, err := pagination.ParseToken(pageToken)
		if err != nil {
			return domain.CommentsPage{}, err
		}
		filtered := commentItems[:0]
		for _, comment := range commentItems {
			after := comment.CreatedAt.After(afterTime) ||
				(comment.CreatedAt.Equal(afterTime) && comment.ID > afterID)
			if after {
				filtered = append(filtered, comment)
			}
		}
		commentItems = filtered
	}

	hasNextPage := len(commentItems) > limit
	if hasNextPage {
		commentItems = commentItems[:limit]
	}

	var nextToken *string
	if hasNextPage && len(commentItems) > 0 {
		last := commentItems[len(commentItems)-1]
		t := pagination.NewToken(last.CreatedAt, last.ID)
		nextToken = &t
	}

	return domain.CommentsPage{CommentItems: commentItems, NextToken: nextToken}, nil
}
