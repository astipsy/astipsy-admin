package user

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminUsersCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUsersCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUsersCreateLogic {
	return &AdminUsersCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUsersCreateLogic) AdminUsersCreate(req *types.UserUpdateRequest) (resp *types.UserCreateResponse, err error) {
	service := admin.NewUserService(l.svcCtx.DB)
	id, err := service.CreateUser(*req)
	if err != nil {
		return nil, err
	}
	return &types.UserCreateResponse{
		ID: id,
	}, nil
}
