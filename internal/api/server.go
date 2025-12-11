package api

import (
	"context"
	"time"

	"github.com/burkebarcode/backend/shared/db/sqlc"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	Router *gin.Engine
	DB *pgxpool.Pool
	Q *sqlc.Queries
}

func NewServer(dbURL string) (*Server, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, err	
	}

	q := sqlc.New(pool)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	s := &Server{
		Router: r,
		DB: pool,
		Q: q,
	}

	s.registerRoutes()
	return s, nil
}

func (s *Server) Close() {
	s.DB.Close()
}
