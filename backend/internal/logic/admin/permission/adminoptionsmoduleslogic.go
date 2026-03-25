package permission

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminOptionsModulesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminOptionsModulesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminOptionsModulesLogic {
	return &AdminOptionsModulesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminOptionsModulesLogic) AdminOptionsModules() (resp []types.LabelValueResponse, err error) {
	service := admin.NewPermissionService(l.svcCtx.DB)
	return service.OptionsModules()
}
