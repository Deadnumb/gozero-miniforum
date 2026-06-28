// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package handler

import (
	"net/http"

	"ZeroExample/app/api/internal/logic"
	"ZeroExample/app/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetScoreHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewGetScoreLogic(r.Context(), svcCtx)
		resp, err := l.GetScore()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
