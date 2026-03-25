package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminModulesUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminModulesUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminModulesUpdateLogic {
	return &AdminModulesUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminModulesUpdateLogic) AdminModulesUpdate(id int32, req *types.ModulesUpdateRequest) (resp *types.AdminIdResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	err = service.UpdateModules(id, *req)
	return &types.AdminIdResponse{
		ID: id,
	}, err
}
