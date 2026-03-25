package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminOptionsComponentsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminOptionsComponentsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminOptionsComponentsLogic {
	return &AdminOptionsComponentsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminOptionsComponentsLogic) AdminOptionsComponents(req *types.AdminOptionsComponentsRequest) (resp []types.LabelValueResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.OptionsComponents(req.Module)
}
