package auth

import (
	"backend/internal/tools"
	"context"
	"net/http"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminUploadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUploadLogic {
	return &AdminUploadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUploadLogic) AdminUpload(r *http.Request) (resp *types.AdminUploadResponse, err error) {
	path, err := tools.UploadAccessUserPicToLocal(r)
	return &types.AdminUploadResponse{
		Path: path,
	}, err
}
