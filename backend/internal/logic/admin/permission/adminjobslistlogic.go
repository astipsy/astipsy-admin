package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminJobsListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminJobsListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminJobsListLogic {
	return &AdminJobsListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminJobsListLogic) AdminJobsList(req *types.JobListRequest) (resp *types.JobResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	list, total, err := service.ListJobs(*req)
	return &types.JobResponse{
		List:  list,
		Total: total,
	}, err
}
