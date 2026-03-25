package user

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminUsersShowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUsersShowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUsersShowLogic {
	return &AdminUsersShowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUsersShowLogic) AdminUsersShow(req *types.AdminIdRequest) (resp *types.UserShowResponse, err error) {
	service := admin.NewUserService(l.svcCtx.DB)
	return service.ShowUser(req.ID)
}
