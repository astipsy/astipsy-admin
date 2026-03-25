package user

import (
	"context"

	"backend/internal/service/admin"
	"backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminUserExportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUserExportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUserExportLogic {
	return &AdminUserExportLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUserExportLogic) AdminUserExport() ([]byte, string, error) {
	service := admin.NewUserService(l.svcCtx.DB)
	return service.ExportUsersExcel()
}
