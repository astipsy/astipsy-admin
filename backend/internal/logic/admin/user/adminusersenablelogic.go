package user

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminUsersEnableLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUsersEnableLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUsersEnableLogic {
	return &AdminUsersEnableLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUsersEnableLogic) AdminUsersEnable(req *types.AdminIdRequest) error {
	service := admin.NewUserService(l.svcCtx.DB)
	return service.ToggleUser(req.ID)
}
