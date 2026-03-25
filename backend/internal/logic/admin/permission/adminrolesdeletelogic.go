package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminRolesDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminRolesDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminRolesDeleteLogic {
	return &AdminRolesDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminRolesDeleteLogic) AdminRolesDelete(req *types.AdminIdRequest) error {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.DeleteRole(req.ID)
}
