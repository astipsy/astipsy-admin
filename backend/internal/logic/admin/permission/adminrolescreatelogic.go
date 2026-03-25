package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminRolesCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminRolesCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminRolesCreateLogic {
	return &AdminRolesCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminRolesCreateLogic) AdminRolesCreate(req *types.RoleUpdateRequest) (resp *types.AdminIdResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	id, err := service.CreateRole(*req)
	return &types.AdminIdResponse{
		ID: id,
	}, err
}
