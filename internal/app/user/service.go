package user

import (
	"context"
	gw "learn_grpc/proto/gen/proto"
)

type UserService struct {
	gw.UnimplementedUserServiceServer
	repo UserRepo
}

func (u *UserService) SignUp(ctx context.Context, in *gw.UserSignUpRequest) (*gw.UserLoginReply, error) {

	_user := &User{
		Email:        in.Email,
		PasswordHash: in.Password,
	}
	err := u.repo.CreateUser(
		ctx,
		_user,
	)
	if err != nil {
		return nil, err
	}

	return nil, nil
}

func NewUserService(repo UserRepo) *UserService {
	return &UserService{
		repo: repo,
	}
}
