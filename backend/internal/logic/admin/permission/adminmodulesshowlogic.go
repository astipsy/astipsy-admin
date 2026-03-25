package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminModulesShowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminModulesShowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminModulesShowLogic {
	return &AdminModulesShowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminModulesShowLogic) AdminModulesShow(req *types.AdminIdRequest) (resp *types.ModulesListResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.ShowModules(req.ID)
}
