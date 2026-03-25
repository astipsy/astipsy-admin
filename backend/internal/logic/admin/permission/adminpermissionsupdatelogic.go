package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminPermissionsUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminPermissionsUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminPermissionsUpdateLogic {
	return &AdminPermissionsUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminPermissionsUpdateLogic) AdminPermissionsUpdate(id int32, req *types.PermissionUpdateRequest) (resp *types.AdminIdResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	err = service.UpdatePermission(id, *req)
	return &types.AdminIdResponse{
		ID: id,
	}, err
}
