package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminPermissionsListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminPermissionsListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminPermissionsListLogic {
	return &AdminPermissionsListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminPermissionsListLogic) AdminPermissionsList(req *types.PermissionListRequest) (resp *types.PermissionResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	list, total, err := service.ListPermissions(*req)
	return &types.PermissionResponse{
		Total: total,
		List:  list,
	}, err
}
