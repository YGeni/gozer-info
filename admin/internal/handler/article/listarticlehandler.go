// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package article

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gozero-info/admin/internal/logic/article"
	"gozero-info/admin/internal/svc"
	"gozero-info/admin/internal/types"
)

func ListArticleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ArticleListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := article.NewListArticleLogic(r.Context(), svcCtx)
		resp, err := l.ListArticle(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
