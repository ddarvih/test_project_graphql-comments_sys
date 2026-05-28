package controller

import (
	"context"

	"github.com/ddarvih/comments-sys/internal/domain"
	"github.com/ddarvih/comments-sys/internal/graph/generated"
	"github.com/ddarvih/comments-sys/internal/graph/gqlerr"
	"github.com/ddarvih/comments-sys/internal/graph/loader"
	"github.com/ddarvih/comments-sys/internal/graph/model"
)

func (r *commentResolver) Replies(ctx context.Context, obj *model.Comment, pageToken *string, limit *int) (*model.CommentPage, error) {
	lim := derefLimit(limit, 20)
	tok := derefToken(pageToken)

	if tok == "" {
		if l := loader.FromContext(ctx); l != nil {
			page, err := l.Load(ctx, obj.ID)
			if err != nil {
				return nil, gqlerr.GraphQLWrap(err)
			}
			return toGQLCommentPage(page), nil
		}
	}

	page, err := r.commentUC.ListReplies(ctx, obj.ID, tok, lim)
	if err != nil {
		return nil, gqlerr.GraphQLWrap(err)
	}
	return toGQLCommentPage(page), nil
}

func (r *mutationResolver) CreatePost(ctx context.Context, input model.CreatePostInput) (*model.Post, error) {
	post, err := r.postUC.Create(ctx, domain.CreatePostInput{
		Title:    input.Title,
		Content:  input.Content,
		AuthorID: input.AuthorID,
	})
	if err != nil {
		return nil, gqlerr.GraphQLWrap(err)
	}
	return toGQLPost(post), nil
}

func (r *mutationResolver) CreateComment(ctx context.Context, input model.CreateCommentInput) (*model.Comment, error) {
	comment, err := r.commentUC.Create(ctx, domain.CreateCommentInput{
		PostID:   input.PostID,
		ParentID: input.ParentID,
		AuthorID: input.AuthorID,
		Content:  input.Content,
	})
	if err != nil {
		return nil, gqlerr.GraphQLWrap(err)
	}
	return toGQLComment(comment), nil
}

func (r *mutationResolver) DisableComments(ctx context.Context, postID string, authorID string) (*model.Post, error) {
	post, err := r.postUC.DisableComments(ctx, postID, authorID)
	if err != nil {
		return nil, gqlerr.GraphQLWrap(err)
	}
	return toGQLPost(post), nil
}

func (r *queryResolver) Posts(ctx context.Context, pageToken *string, limit *int) (*model.PostPage, error) {
	page, err := r.postUC.List(ctx, derefToken(pageToken), derefLimit(limit, 20))
	if err != nil {
		return nil, gqlerr.GraphQLWrap(err)
	}
	return toGQLPostPage(page), nil
}

func (r *queryResolver) Post(ctx context.Context, id string) (*model.Post, error) {
	post, err := r.postUC.GetByID(ctx, id)
	if err != nil {
		return nil, gqlerr.GraphQLWrap(err)
	}
	return toGQLPost(post), nil
}

func (r *queryResolver) Comment(ctx context.Context, id string) (*model.Comment, error) {
	comment, err := r.commentUC.GetByID(ctx, id)
	if err != nil {
		return nil, gqlerr.GraphQLWrap(err)
	}
	return toGQLComment(comment), nil
}

func (r *queryResolver) Comments(ctx context.Context, postID string, pageToken *string, limit *int) (*model.CommentPage, error) {
	page, err := r.commentUC.ListByPostID(ctx, postID, derefToken(pageToken), derefLimit(limit, 20))
	if err != nil {
		return nil, gqlerr.GraphQLWrap(err)
	}
	return toGQLCommentPage(page), nil
}

func (r *subscriptionResolver) CommentAdded(ctx context.Context, postID string) (<-chan *model.Comment, error) {
	ch := make(chan *model.Comment, 1)
	domainCh, unsub := r.pubsub.Subscribe(postID)
	go func() {
		defer close(ch)
		defer unsub()
		for {
			select {
			case c, ok := <-domainCh:
				if !ok {
					return
				}
				ch <- toGQLComment(&c)
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch, nil
}

func (r *Resolver) Comment() generated.CommentResolver { return &commentResolver{r} }

func (r *Resolver) Mutation() generated.MutationResolver { return &mutationResolver{r} }

func (r *Resolver) Query() generated.QueryResolver { return &queryResolver{r} }

func (r *Resolver) Subscription() generated.SubscriptionResolver { return &subscriptionResolver{r} }

type commentResolver struct{ *Resolver }
type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
type subscriptionResolver struct{ *Resolver }
