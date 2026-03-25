package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminDepartmentsUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminDepartmentsUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminDepartmentsUpdateLogic {
	return &AdminDepartmentsUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminDepartmentsUpdateLogic) AdminDepartmentsUpdate(id int32, req *types.DepartmentUpdateRequest) (resp *types.AdminIdResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	err = service.UpdateDepartment(id, *req)
	return &types.AdminIdResponse{
		ID: id,
	}, err
}
