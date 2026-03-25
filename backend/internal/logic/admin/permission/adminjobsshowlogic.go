package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminJobsShowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminJobsShowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminJobsShowLogic {
	return &AdminJobsShowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminJobsShowLogic) AdminJobsShow(req *types.AdminIdRequest) (resp *types.JobListResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.ShowJob(req.ID)
}
