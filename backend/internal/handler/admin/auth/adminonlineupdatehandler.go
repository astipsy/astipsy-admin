package auth

import (
	"net/http"

	"backend/internal/logic/admin/auth"
	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func AdminOnlineUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserOnlineUpdateRequest
		if err := httpx.Parse(r, &req); err != nil {
			data := map[string]interface{}{
				"code":    10005,
				"message": err.Error(),
				"data":    nil,
			}
			httpx.OkJsonCtx(r.Context(), w, data)
			return
		}

		l := auth.NewAdminOnlineUpdateLogic(r.Context(), svcCtx)
		err := l.AdminOnlineUpdate(&req)
		if err != nil {
			data := map[string]interface{}{
				"code":    10005,
				"message": err.Error(),
				"data":    nil,
			}
			httpx.OkJsonCtx(r.Context(), w, data)
			return
		} else {

			data := map[string]interface{}{
				"code":    10000,
				"message": "Successful!",
				"data":    nil,
			}
			httpx.OkJsonCtx(r.Context(), w, data)

		}
	}
}
