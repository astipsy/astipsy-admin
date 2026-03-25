package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminModulesListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminModulesListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminModulesListLogic {
	return &AdminModulesListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminModulesListLogic) AdminModulesList() (resp *types.ModulesResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	list, total, err := service.ListModules()
	return &types.ModulesResponse{
		List:  list,
		Total: total,
	}, err
}
