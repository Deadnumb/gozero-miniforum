// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package handler

import (
	"net/http"

	"ZeroExample/app/api/internal/logic"
	"ZeroExample/app/api/internal/svc"
	"ZeroExample/app/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ListPostHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ListPostReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewListPostLogic(r.Context(), svcCtx)
		resp, err := l.ListPost(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
