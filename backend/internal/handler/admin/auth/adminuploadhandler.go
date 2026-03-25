package auth

import (
	"net/http"

	"backend/internal/logic/admin/auth"
	"backend/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func AdminUploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := auth.NewAdminUploadLogic(r.Context(), svcCtx)
		resp, err := l.AdminUpload(r)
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
				"message": "Successful",
				"data":    resp,
			}
			httpx.OkJsonCtx(r.Context(), w, data)
			return

		}
	}
}
