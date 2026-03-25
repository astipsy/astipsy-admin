package auth

import (
	"backend/internal/service/admin"
	"backend/internal/tools"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminOnlineLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminOnlineLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminOnlineLogic {
	return &AdminOnlineLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminOnlineLogic) AdminOnline() (resp *types.OnlineResponse, err error) {
	userID := tools.UserIDFrom(l.ctx)
	service := admin.NewAuthService(l.svcCtx.DB)
	resp, err = service.Online(userID)
	return
}
