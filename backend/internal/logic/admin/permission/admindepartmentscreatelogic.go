package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminDepartmentsCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminDepartmentsCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminDepartmentsCreateLogic {
	return &AdminDepartmentsCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminDepartmentsCreateLogic) AdminDepartmentsCreate(req *types.DepartmentUpdateRequest) (resp *types.AdminIdResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	id, err := service.CreateDepartment(*req)
	if err != nil {
		return nil, err
	}
	return &types.AdminIdResponse{
		ID: id,
	}, nil
}
