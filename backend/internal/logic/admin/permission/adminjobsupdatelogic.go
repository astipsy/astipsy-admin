package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminJobsUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminJobsUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminJobsUpdateLogic {
	return &AdminJobsUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminJobsUpdateLogic) AdminJobsUpdate(id int32, req *types.JobUpdateRequest) (resp *types.AdminIdResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	err = service.UpdateJob(id, *req)
	return &types.AdminIdResponse{
		ID: id,
	}, err
}
