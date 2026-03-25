package user

import (
	"backend/internal/service/admin"
	"backend/internal/tools"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminUsersUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUsersUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUsersUpdateLogic {
	return &AdminUsersUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUsersUpdateLogic) AdminUsersUpdate(req *types.UserUpdateRequest) error {
	userID := tools.UserIDFrom(l.ctx)
	service := admin.NewUserService(l.svcCtx.DB)
	return service.UpdateUser(userID, *req)
}
