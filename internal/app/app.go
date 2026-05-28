package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ddarvih/comments-sys/internal/config"
	"github.com/ddarvih/comments-sys/internal/graph/controller"
	"github.com/ddarvih/comments-sys/internal/graph/generated"
	"github.com/ddarvih/comments-sys/internal/graph/loader"
	"github.com/ddarvih/comments-sys/internal/pubsub"
	"github.com/ddarvih/comments-sys/internal/repository/inmemory"
	pgmigrate "github.com/ddarvih/comments-sys/internal/repository/postgres"
	pgcomment "github.com/ddarvih/comments-sys/internal/repository/postgres/comment"
	pgpost "github.com/ddarvih/comments-sys/internal/repository/postgres/post"
	commentusecase "github.com/ddarvih/comments-sys/internal/usecase/comment"
	postusecase "github.com/ddarvih/comments-sys/internal/usecase/post"
)

const (
	serverReadTimeout              = 15 * time.Second
	serverWriteTimeout             = 15 * time.Second
	websocketKeepAlivePingInterval = 10 * time.Second
	repliesBatchSize               = 2
)

type App struct {
	server *http.Server
}

func New(cfg *config.Config) (*App, error) {
	pubSub := pubsub.New()
	postUC, commentUC, err := initUsecases(cfg, pubSub)
	if err != nil {
		return nil, err
	}

	ctrl := controller.New(postUC, commentUC, pubSub)

	mux := http.NewServeMux()
	mux.Handle("/graphql", withRepliesLoader(commentUC, newGraphQLHandler(ctrl)))
	mux.Handle("/", playground.Handler("GraphQL Playground", "/graphql"))

	return &App{
		server: &http.Server{
			Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
			Handler:      mux,
			ReadTimeout:  serverReadTimeout,
			WriteTimeout: serverWriteTimeout,
		},
	}, nil
}

func (a *App) Run() error {
	return a.server.ListenAndServe()
}

func (a *App) Shutdown(ctx context.Context) error {
	return a.server.Shutdown(ctx)
}

func initUsecases(cfg *config.Config, ps *pubsub.PubSub) (controller.PostUsecase, controller.CommentUsecase, error) {
	switch cfg.StorageType {
	case config.StorageTypePostgres:
		dsn := cfg.BuildPostgresDSN()
		poolCfg, err := pgxpool.ParseConfig(dsn)
		if err != nil {
			return nil, nil, fmt.Errorf("(app) parse postgres config problems: %w", err)
		}
		poolCfg.MaxConns = cfg.PG.MaxConn
		pool, err := pgxpool.NewWithConfig(context.Background(), poolCfg)
		if err != nil {
			return nil, nil, fmt.Errorf("(app) connect postgres problems: %w", err)
		}
		if err = pgmigrate.RunMigrations(dsn); err != nil {
			return nil, nil, fmt.Errorf("(app) problems while run migrations: %w", err)
		}
		postRepo := pgpost.NewRepository(pool)
		commentRepo := pgcomment.NewRepository(pool)
		return postusecase.New(postRepo), commentusecase.New(commentRepo, postRepo, ps), nil

	default:
		postRepo := inmemory.NewPostRepository()
		commentRepo := inmemory.NewCommentRepository()
		return postusecase.New(postRepo), commentusecase.New(commentRepo, postRepo, ps), nil
	}
}

func withRepliesLoader(commentUC controller.CommentUsecase, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l := loader.New(repliesBatchSize, commentUC.ListRepliesBatch)
		next.ServeHTTP(w, r.WithContext(loader.NewContext(r.Context(), l)))
	})
}

func newGraphQLHandler(ctrl *controller.Resolver) *handler.Server {
	srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{Resolvers: ctrl}))
	srv.AddTransport(transport.Websocket{
		KeepAlivePingInterval: websocketKeepAlivePingInterval,
	})
	return srv
}
