package auth

import (
	"backend/internal/dao"
	"backend/internal/model"
	"backend/internal/service/admin"
	"backend/internal/tools"
	"context"

	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminLoginLogic struct {
	logx.Logger
	ctx           context.Context
	svcCtx        *svc.ServiceContext
	logLoginModel *model.AdminLogLoginModel
}

func NewAdminLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminLoginLogic {
	return &AdminLoginLogic{
		Logger:        logx.WithContext(ctx),
		ctx:           ctx,
		svcCtx:        svcCtx,
		logLoginModel: model.NewAdminLogLoginModel(svcCtx.DB),
	}
}

func (l *AdminLoginLogic) AdminLogin(req *types.LoginRequest) (resp *types.LoginResponse, err error) {
	loginIP := tools.StrFromAny(tools.ClientIPFrom(l.ctx))
	ua := tools.StrFromAny(tools.UserAgentFrom(l.ctx))
	browser, platform := tools.ParseBrowserPlatform(ua)

	service := admin.NewAuthService(l.svcCtx.DB)
	token, err := service.Login(req, loginIP)

	if err != nil {
		defer func() {
			_ = l.logLoginModel.Create(dao.AdminLogLogin{
				Account:  req.Email,
				LoginIP:  loginIP,
				Browser:  browser,
				Platform: platform,
				Status:   2,
			})
		}()
		return nil, err
	}

	defer func() {
		_ = l.logLoginModel.Create(dao.AdminLogLogin{
			Account:  req.Email,
			LoginIP:  loginIP,
			Browser:  browser,
			Platform: platform,
			Status:   1,
		})
	}()

	return &types.LoginResponse{Token: token}, nil
}
