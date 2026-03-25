package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminDepartmentsListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminDepartmentsListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminDepartmentsListLogic {
	return &AdminDepartmentsListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminDepartmentsListLogic) AdminDepartmentsList(req *types.DepartmentListRequest) (resp *types.DepartmentResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	list, total, err := service.ListDepartments(*req)
	if err != nil {
		return nil, err
	}
	return &types.DepartmentResponse{
		List:  list,
		Total: total,
	}, nil
}
