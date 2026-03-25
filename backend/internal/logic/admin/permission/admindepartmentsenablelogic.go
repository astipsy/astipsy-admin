package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminDepartmentsEnableLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminDepartmentsEnableLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminDepartmentsEnableLogic {
	return &AdminDepartmentsEnableLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminDepartmentsEnableLogic) AdminDepartmentsEnable(req *types.AdminIdRequest) error {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.ToggleDepartment(req.ID)
}
