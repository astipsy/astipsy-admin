package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminDepartmentsShowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminDepartmentsShowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminDepartmentsShowLogic {
	return &AdminDepartmentsShowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminDepartmentsShowLogic) AdminDepartmentsShow(req *types.AdminIdRequest) (resp *types.DepartmentShowResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.ShowDepartment(req.ID)
}
