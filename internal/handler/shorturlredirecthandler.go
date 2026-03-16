// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"shorterner/internal/logic"
	"shorterner/internal/svc"
	"shorterner/internal/types"
	"shorterner/internal/utils"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func ShortUrlRedirectHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ShortUrlRedirectRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		ctx := utils.WithClientIP(r.Context(), r)
		l := logic.NewShortUrlRedirectLogic(ctx, svcCtx)
		resp, err := l.ShortUrlRedirect(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		}
		http.Redirect(w, r, resp, http.StatusFound)
	}
}
