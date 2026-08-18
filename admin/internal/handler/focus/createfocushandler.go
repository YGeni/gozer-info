// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package focus

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gozero-info/admin/internal/logic/focus"
	"gozero-info/admin/internal/svc"
	"gozero-info/admin/internal/types"
)

func CreateFocusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.FocusCreateReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := focus.NewCreateFocusLogic(r.Context(), svcCtx)
		resp, err := l.CreateFocus(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
