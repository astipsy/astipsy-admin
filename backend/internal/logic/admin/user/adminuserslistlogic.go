package user

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminUsersListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUsersListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUsersListLogic {
	return &AdminUsersListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUsersListLogic) AdminUsersList(req *types.UserListRequest) (resp *types.UserResponse, err error) {
	service := admin.NewUserService(l.svcCtx.DB)
	list, total, err := service.ListUsers(*req)
	if err != nil {
		return nil, err
	}
	return &types.UserResponse{
		List:  list,
		Total: total,
	}, nil
}
