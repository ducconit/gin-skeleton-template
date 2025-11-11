package auth

import (
	"app/api/utils"
	"app/models"
	"app/services"

	"github.com/ducconit/gobase/hash"
	"github.com/ducconit/gobase/httputil"
	"github.com/gin-gonic/gin"
)

type RegisterRequest struct {
	DisplayName string `json:"display_name" binding:"required,max=100"`
	Username    string `json:"username" binding:"required,max=50"`
	Email       string `json:"email" binding:"required,email=strict"`
	Password    string `json:"password" binding:"required,min=3,max=50"`
}

func (h *Handler) Register(c *gin.Context) {
	var payload RegisterRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		utils.JsonValidationError(c, err, map[string]string{
			"email.required": "Email is required",
			"email.email":    "Email is invalid",
		})
		return
	}

	userData := &models.User{
		DisplayName:  payload.DisplayName,
		Username:     payload.Username,
		Email:        payload.Email,
		PasswordHash: hash.Make(payload.Password),
	}

	user, err := h.us.CreateUser(c, userData, services.UserCreateOption{})
	if err != nil {
		utils.JsonError(c, err)
		return
	}

	httputil.Success(c, user, "")
}
