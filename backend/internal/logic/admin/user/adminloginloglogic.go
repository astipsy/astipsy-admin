package user

import (
	"backend/internal/service/admin"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminLoginLogLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminLoginLogLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminLoginLogLogic {
	return &AdminLoginLogLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminLoginLogLogic) AdminLoginLog(req *types.LoginLogRequest) (resp *types.LoginLogResponse, err error) {
	service := admin.NewUserService(l.svcCtx.DB)
	list, total, err := service.ListLoginLogs(*req)
	if err != nil {
		return nil, err
	}
	return &types.LoginLogResponse{
		List:  list,
		Total: total,
	}, nil
}
