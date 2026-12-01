package service

import (
	"context"
	"wh-auth-service/app/model/entity"
	"wh-auth-service/app/model/request"
)

type AuthServiceInterface interface {
	AuthRegister(ctx context.Context, req request.RegisterRequest) (string, int, error)
	AuthLogin(ctx context.Context, req request.LoginRequest) (entity.User, entity.AccessToken, int, error)
	AuthLogout(ctx context.Context) (int, error)
	UserGetList(ctx context.Context) ([]entity.User, int, error)
	UserGetByID(ctx context.Context, uid string) (entity.User, int, error)
	UserUpdate(ctx context.Context, uid string, req request.UserUpdateRequest) (int, error)
	UserDelete(ctx context.Context, uid string) (int, error)
}
