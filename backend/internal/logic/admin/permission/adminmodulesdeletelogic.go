package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminModulesDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminModulesDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminModulesDeleteLogic {
	return &AdminModulesDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminModulesDeleteLogic) AdminModulesDelete(req *types.AdminIdRequest) error {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.DeleteModules(req.ID)
}
