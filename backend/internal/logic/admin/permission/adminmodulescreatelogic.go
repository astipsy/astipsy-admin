package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminModulesCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminModulesCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminModulesCreateLogic {
	return &AdminModulesCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminModulesCreateLogic) AdminModulesCreate(req *types.ModulesCreateRequest) (resp *types.AdminIdResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	id, err := service.CreateModules(*req)
	return &types.AdminIdResponse{
		ID: id,
	}, err
}
