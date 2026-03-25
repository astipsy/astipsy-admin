package auth

import (
	"backend/internal/service/admin"
	"backend/internal/tools"
	"context"

	"backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminLogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminLogoutLogic {
	return &AdminLogoutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminLogoutLogic) AdminLogout() error {
	userID := tools.UserIDFrom(l.ctx)
	service := admin.NewAuthService(l.svcCtx.DB)
	service.Logout(userID)
	return nil
}
