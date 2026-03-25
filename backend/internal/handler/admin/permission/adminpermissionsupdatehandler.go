package permission

import (
	"net/http"
	"strconv"

	"backend/internal/logic/admin/permission"
	"backend/internal/svc"
	"backend/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func AdminPermissionsUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PermissionUpdateRequest
		if err := httpx.Parse(r, &req); err != nil {
			data := map[string]interface{}{
				"code":    10005,
				"message": err.Error(),
				"data":    nil,
			}
			httpx.OkJsonCtx(r.Context(), w, data)
			return
		}

		id, err := strconv.Atoi(pathvar.Vars(r)["id"])
		if err != nil || id <= 0 {
			data := map[string]interface{}{
				"code":    10005,
				"message": "参数错误",
				"data":    nil,
			}
			httpx.OkJsonCtx(r.Context(), w, data)
			return
		}

		l := permission.NewAdminPermissionsUpdateLogic(r.Context(), svcCtx)
		resp, err := l.AdminPermissionsUpdate(int32(id), &req)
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
