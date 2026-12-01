package service

import (
	"context"
	"wh-auth-service/app/model/entity"
	"wh-auth-service/app/model/request"
)

type RoleServiceInterface interface {
	RoleCreate(ctx context.Context, req request.RoleCreateRequest) (int, int, error)
	RoleGetByID(ctx context.Context, id int) (entity.Role, int, error)
	RoleGetList(ctx context.Context) ([]entity.Role, int, error)
	RoleUpdate(ctx context.Context, id int, req request.RoleUpdateRequest) (int, error)
	RoleDelete(ctx context.Context, id int) (int, error)
}
