package user

import (
	"backend/internal/service/admin"
	"backend/internal/tools"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminOperateLogLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminOperateLogLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminOperateLogLogic {
	return &AdminOperateLogLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminOperateLogLogic) AdminOperateLog(req *types.OperateLogRequest) (resp *types.OperateLogResponse, err error) {
	userID := tools.UserIDFrom(l.ctx)
	service := admin.NewUserService(l.svcCtx.DB)
	list, total, err := service.ListOperateLogs(*req, userID)
	if err != nil {
		return nil, err
	}
	return &types.OperateLogResponse{
		List:  list,
		Total: total,
	}, nil
}
