package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminJobsCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminJobsCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminJobsCreateLogic {
	return &AdminJobsCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminJobsCreateLogic) AdminJobsCreate(req *types.JobUpdateRequest) (resp *types.AdminIdResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	id, err := service.CreateJob(*req)
	return &types.AdminIdResponse{
		ID: id,
	}, err
}
