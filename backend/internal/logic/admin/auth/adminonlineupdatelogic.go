package auth

import (
	"backend/internal/service/admin"
	"backend/internal/tools"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminOnlineUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminOnlineUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminOnlineUpdateLogic {
	return &AdminOnlineUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminOnlineUpdateLogic) AdminOnlineUpdate(req *types.UserOnlineUpdateRequest) error {
	userID := tools.UserIDFrom(l.ctx)
	service := admin.NewAuthService(l.svcCtx.DB)
	err := service.UpdateOnline(req, userID)
	return err
}
