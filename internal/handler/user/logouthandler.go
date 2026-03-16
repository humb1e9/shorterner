// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"net/http"
	"strings"

	"shorterner/internal/logic/user"
	"shorterner/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func LogOutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			httpx.WriteJsonCtx(r.Context(), w, http.StatusUnauthorized, map[string]string{"message": "invalid authorization header"})
			return
		}
		token := parts[1]

		l := user.NewLogOutLogic(r.Context(), svcCtx)
		resp, err := l.LogOut(token)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
