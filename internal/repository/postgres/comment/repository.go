package comment

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ddarvih/comments-sys/internal/apperr"
	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/pagination"
	db "github.com/ddarvih/comments-sys/internal/repository/postgres/comment/sqlc"
)

const defaultLimit = 20

type Repository struct {
	q *db.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{q: db.New(pool)}
}

func (r *Repository) Create(ctx context.Context, comment domain.Comment) (*domain.Comment, error) {
	id, err := uuid.Parse(comment.ID)
	if err != nil {
		return nil, fmt.Errorf("(comment creation) invalid id: %w", err)
	}
	postID, err := uuid.Parse(comment.PostID)
	if err != nil {
		return nil, fmt.Errorf("(comment creation) invalid post_id: %w", err)
	}

	row, err := r.q.CreateComment(ctx, db.CreateCommentParams{
		ID:       id,
		PostID:   postID,
		ParentID: strPtrToPgUUID(comment.ParentID),
		AuthorID: comment.AuthorID,
		Content:  comment.Content,
		Path:     comment.Path,
		Depth:    int32(comment.Depth),
	})
	if err != nil {
		return nil, fmt.Errorf("(comment creation) problem: %w", err)
	}
	return fromDB(row), nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*domain.Comment, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, apperr.ErrNotFound
	}

	row, err := r.q.GetCommentByID(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("(comment GetByID) problem: %w", err)
	}
	return fromDB(row), nil
}

func (r *Repository) ListByPostID(ctx context.Context, postID string, pageToken string, limit int) (domain.CommentsPage, error) {
	if limit <= 0 {
		limit = defaultLimit
	}

	uid, err := uuid.Parse(postID)
	if err != nil {
		return domain.CommentsPage{}, apperr.ErrNotFound
	}

	var rows []db.Comment

	if pageToken == "" {
		rows, err = r.q.ListTopLevelCommentsFromStart(ctx, db.ListTopLevelCommentsFromStartParams{
			PostID: uid,
			Limit:  int32(limit + 1),
		})
	} else {
		afterTime, afterID, decErr := pagination.ParseToken(pageToken)
		if decErr != nil {
			return domain.CommentsPage{}, decErr
		}
		afterUID, parseErr := uuid.Parse(afterID)
		if parseErr != nil {
			return domain.CommentsPage{}, apperr.ErrInvalidPageToken
		}
		rows, err = r.q.ListTopLevelComments(ctx, db.ListTopLevelCommentsParams{
			PostID:    uid,
			CreatedAt: afterTime,
			ID:        afterUID,
			Limit:     int32(limit + 1),
		})
	}
	if err != nil {
		return domain.CommentsPage{}, fmt.Errorf("(comment ListByPostID) problem: %w", err)
	}

	return buildPage(rows, limit), nil
}

func (r *Repository) ListReplies(ctx context.Context, parentID string, pageToken string, limit int) (domain.CommentsPage, error) {
	if limit <= 0 {
		limit = defaultLimit
	}

	uid, err := uuid.Parse(parentID)
	if err != nil {
		return domain.CommentsPage{}, apperr.ErrNotFound
	}

	var rows []db.Comment

	if pageToken == "" {
		rows, err = r.q.ListRepliesFromStart(ctx, db.ListRepliesFromStartParams{
			ParentID: uid,
			Limit:    int32(limit + 1),
		})
	} else {
		afterTime, afterID, decErr := pagination.ParseToken(pageToken)
		if decErr != nil {
			return domain.CommentsPage{}, decErr
		}
		afterUID, parseErr := uuid.Parse(afterID)
		if parseErr != nil {
			return domain.CommentsPage{}, apperr.ErrInvalidPageToken
		}
		rows, err = r.q.ListReplies(ctx, db.ListRepliesParams{
			ParentID:  uid,
			CreatedAt: afterTime,
			ID:        afterUID,
			Limit:     int32(limit + 1),
		})
	}
	if err != nil {
		return domain.CommentsPage{}, fmt.Errorf("(comment ListReplies) problem: %w", err)
	}

	return buildPage(rows, limit), nil
}

func (r *Repository) ListRepliesBatch(ctx context.Context, parentIDs []string, limit int) (map[string]domain.CommentsPage, error) {
	if limit <= 0 {
		limit = defaultLimit
	}

	uids := make([]uuid.UUID, 0, len(parentIDs))
	for _, id := range parentIDs {
		uid, err := uuid.Parse(id)
		if err != nil {
			return nil, apperr.ErrNotFound
		}
		uids = append(uids, uid)
	}

	rows, err := r.q.ListRepliesBatch(ctx, uids, int32(limit))
	if err != nil {
		return nil, fmt.Errorf("(comment ListRepliesBatch) problem: %w", err)
	}

	groups := make(map[string][]db.Comment, len(parentIDs))
	for _, row := range rows {
		key := uuid.UUID(row.ParentID.Bytes).String()
		groups[key] = append(groups[key], row)
	}

	result := make(map[string]domain.CommentsPage, len(parentIDs))
	for _, pid := range parentIDs {
		result[pid] = buildPage(groups[pid], limit)
	}
	return result, nil
}

func fromDB(comment db.Comment) *domain.Comment {
	return &domain.Comment{
		ID:        comment.ID.String(),
		PostID:    comment.PostID.String(),
		ParentID:  pgUUIDToPtr(comment.ParentID),
		AuthorID:  comment.AuthorID,
		Content:   comment.Content,
		Path:      comment.Path,
		Depth:     int(comment.Depth),
		CreatedAt: comment.CreatedAt,
	}
}

func buildPage(rows []db.Comment, limit int) domain.CommentsPage {
	hasNextPage := len(rows) > limit
	if hasNextPage {
		rows = rows[:limit]
	}

	items := make([]domain.Comment, len(rows))
	for i, r := range rows {
		items[i] = *fromDB(r)
	}

	var nextToken *string
	if hasNextPage && len(items) > 0 {
		last := items[len(items)-1]
		t := pagination.NewToken(last.CreatedAt, last.ID)
		nextToken = &t
	}

	return domain.CommentsPage{CommentItems: items, NextToken: nextToken}
}

func pgUUIDToPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	s := uuid.UUID(u.Bytes).String()
	return &s
}

func strPtrToPgUUID(s *string) pgtype.UUID {
	if s == nil {
		return pgtype.UUID{}
	}
	id, err := uuid.Parse(*s)
	if err != nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: id, Valid: true}
}
