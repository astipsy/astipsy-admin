package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminPermissionsEnableLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminPermissionsEnableLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminPermissionsEnableLogic {
	return &AdminPermissionsEnableLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminPermissionsEnableLogic) AdminPermissionsEnable(req *types.AdminIdRequest) error {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.TogglePermission(req.ID)
}
