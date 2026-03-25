package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminRolesShowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminRolesShowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminRolesShowLogic {
	return &AdminRolesShowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminRolesShowLogic) AdminRolesShow(req *types.RoleShowRequest) (resp *types.RoleShowResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.ShowRole(req.ID, req.From)
}
