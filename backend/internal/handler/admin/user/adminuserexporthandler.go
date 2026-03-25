package user

import (
	"net/http"
	"net/url"

	"backend/internal/logic/admin/user"
	"backend/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func AdminUserExportHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := user.NewAdminUserExportLogic(r.Context(), svcCtx)
		b, filename, err := l.AdminUserExport()
		if err != nil {
			data := map[string]interface{}{
				"code":    10005,
				"message": err.Error(),
				"data":    nil,
			}
			httpx.OkJsonCtx(r.Context(), w, data)
			return
		}

		if filename == "" {
			filename = "users.xls"
		}

		w.Header().Set("Content-Type", "application/vnd.ms-excel; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filename))
		w.Header().Set("filename", filename)
		w.Header().Set("Access-Control-Expose-Headers", "filename,Content-Disposition")
		_, _ = w.Write(b)
		return
	}
}
