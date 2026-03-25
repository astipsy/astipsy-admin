package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminPermissionsCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminPermissionsCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminPermissionsCreateLogic {
	return &AdminPermissionsCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminPermissionsCreateLogic) AdminPermissionsCreate(req *types.PermissionUpdateRequest) (resp *types.AdminIdResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	id, err := service.CreatePermission(*req)
	return &types.AdminIdResponse{
		ID: id,
	}, err

}
