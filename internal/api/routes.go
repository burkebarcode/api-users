package api

import (
	"github.com/burkebarcode/backend/services/api-users/internal/api/handlers"
	"github.com/gin-gonic/gin"
)

func (s *Server) registerRoutes() {
	h := handlers.NewUsersHandler(s.Q)

	s.Router.GET("/health", s.health)

	v1 := s.Router.Group("/v1")
	{
		users := v1.Group("/users")
		{
			users.POST("", h.CreateUser)
			users.GET("/:id", h.GetUserByID)
			users.GET("", h.GetUserByEmail)
		}
	}
}

func (s *Server) health(c *gin.Context) {
	c.JSON(200, gin.H{"status": "ok"})
}
