package services

import (
	"app/db"
	"app/models"
	"context"

	"github.com/ducconit/gobase/hash"
	"github.com/ducconit/gobase/utils"
)

type UserCreateOption struct {
}

func (s *UserService) CreateUser(ctx context.Context, user *models.User, opt UserCreateOption) (*models.User, error) {
	if user.ID == "" {
		user.ID = utils.GenerateULID()
	}
	if user.Status == "" {
		user.Status = models.UserStatusActive
	}
	if !hash.IsHash(user.PasswordHash) {
		user.PasswordHash = hash.Make(user.PasswordHash)
	}

	if err := db.User.WithContext(ctx).Create(user); err != nil {
		return nil, err
	}

	return user, nil
}
