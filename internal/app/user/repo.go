package user

import (
	"context"

	"gorm.io/gorm"
)

type UserRepo interface {
	CreateUser(ctx context.Context, user *User) error
}

type userRepo struct {
	db  *gorm.DB
	dbG gorm.Interface[User]
}

func (u *userRepo) CreateUser(ctx context.Context, user *User) error {
	return u.dbG.Create(ctx, user)
}

func NewUserRepo(db *gorm.DB) UserRepo {
	return &userRepo{db: db, dbG: gorm.G[User](db)}
}
