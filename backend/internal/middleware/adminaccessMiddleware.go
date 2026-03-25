package middleware

import (
	"backend/internal/model"
	"backend/internal/tools"
	"errors"
	"net/http"

	"gorm.io/gorm"
)

type AdminAccessMiddleware struct {
	db        *gorm.DB
	userModel *model.AdminUsersModel
}

func NewAdminAccessMiddleware(db *gorm.DB) *AdminAccessMiddleware {
	return &AdminAccessMiddleware{
		db:        db,
		userModel: model.NewAdminUsersModel(db),
	}
}

func (m *AdminAccessMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := tokenFrom(r)
		if token == "" {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}
		userInfo, err := m.userModel.GetByToken(token)

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		ctx := tools.WithUserID(r.Context(), userInfo.ID)
		r = r.WithContext(ctx)
		next(w, r)
		return
	}
}

func tokenFrom(r *http.Request) string {
	v := r.Header.Get("authorization")
	if len(v) > 7 && v[:7] == "Bearer " {
		return v[7:]
	}
	return ""
}
