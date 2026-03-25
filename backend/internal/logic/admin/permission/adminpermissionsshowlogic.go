package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminPermissionsShowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminPermissionsShowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminPermissionsShowLogic {
	return &AdminPermissionsShowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminPermissionsShowLogic) AdminPermissionsShow(req *types.AdminIdRequest) (resp *types.PermissionShowResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.ShowPermission(req.ID)
}
