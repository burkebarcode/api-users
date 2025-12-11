package handlers

import (
	"net/http"
	"github.com/burkebarcode/backend/shared/db/sqlc"
	"github.com/burkebarcode/backend/shared/functions"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"strings"
)

type UsersHandler struct {
	Q *sqlc.Queries
}

func NewUsersHandler(q *sqlc.Queries) *UsersHandler {
	return &UsersHandler{Q: q}
}

type CreateUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Handle   string `json:"handle" binding:"required"`
	Password string `json:"password" binding:"required,min=8"`
}

func (h *UsersHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Normalize
	req.Handle = strings.ToLower(strings.TrimSpace(req.Handle))
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Hash password
	pwHash, err := functions.HashPassword(req.Password, functions.DefaultParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	id := uuid.New()
	u, err := h.Q.CreateUser(c.Request.Context(), sqlc.CreateUserParams{
		ID:           pgtype.UUID{Bytes: id, Valid: true},
		Email:        req.Email,
		Handle:       req.Handle,
		PasswordHash: pwHash,
	})

	if err != nil {
		// you may want to check for unique violations here
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	u.PasswordHash = ""
	c.JSON(http.StatusCreated, u)
}

func (h *UsersHandler) GetUserByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid uuid"})
		return
	}

	u, err := h.Q.GetUserByID(c.Request.Context(), pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		// sqlc returns pgx.ErrNoRows for not found
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, u)
}

func (h *UsersHandler) GetUserByEmail(c *gin.Context) {
	email := c.Query("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email query param required"})
		return
	}

	u, err := h.Q.GetUserByEmail(c.Request.Context(), email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, u)
}
