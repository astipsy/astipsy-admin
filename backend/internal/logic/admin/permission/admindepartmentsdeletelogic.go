package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminDepartmentsDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminDepartmentsDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminDepartmentsDeleteLogic {
	return &AdminDepartmentsDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminDepartmentsDeleteLogic) AdminDepartmentsDelete(req *types.AdminIdRequest) error {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.DeleteDepartment(req.ID)
}
