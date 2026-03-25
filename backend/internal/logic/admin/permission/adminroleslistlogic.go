package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminRolesListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminRolesListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminRolesListLogic {
	return &AdminRolesListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminRolesListLogic) AdminRolesList(req *types.RoleListRequest) (resp *types.RoleResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	list, total, err := service.ListRoles(*req)
	return &types.RoleResponse{
		Total: total,
		List:  list,
	}, err
}
