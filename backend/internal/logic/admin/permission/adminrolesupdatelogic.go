package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminRolesUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminRolesUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminRolesUpdateLogic {
	return &AdminRolesUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminRolesUpdateLogic) AdminRolesUpdate(id int32, req *types.RoleUpdateRequest) (resp *types.AdminIdResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	err = service.UpdateRole(id, *req)
	return &types.AdminIdResponse{
		ID: id,
	}, err
}
