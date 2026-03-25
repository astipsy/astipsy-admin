package user

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminUsersDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUsersDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUsersDeleteLogic {
	return &AdminUsersDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUsersDeleteLogic) AdminUsersDelete(req *types.AdminIdRequest) error {
	service := admin.NewUserService(l.svcCtx.DB)
	return service.DeleteUser(req.ID)
}
