package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminOptionsControllersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminOptionsControllersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminOptionsControllersLogic {
	return &AdminOptionsControllersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminOptionsControllersLogic) AdminOptionsControllers(req *types.AdminOptionsComponentsRequest) (resp []types.LabelValueResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.OptionsControllers(req.Module)
}
