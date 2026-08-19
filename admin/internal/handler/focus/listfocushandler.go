// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package focus

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gozero-info/admin/internal/logic/focus"
	"gozero-info/admin/internal/svc"
)

func ListFocusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := focus.NewListFocusLogic(r.Context(), svcCtx)
		resp, err := l.ListFocus()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
