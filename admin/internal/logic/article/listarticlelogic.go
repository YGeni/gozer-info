// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package article

import (
	"context"

	"gozero-info/admin/internal/biz"
	"gozero-info/admin/internal/svc"
	"gozero-info/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListArticleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListArticleLogic {
	return &ListArticleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListArticleLogic) ListArticle(req *types.ArticleListReq) (resp *types.CommonResponse, err error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	var total int64
	l.svcCtx.DB.Model(&types.ArticleCreateReq{}).Count(&total)

	var list []*types.ArticleCreateReq
	l.svcCtx.DB.Model(&types.ArticleCreateReq{}).
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Order("id desc").
		Find(&list)

	return biz.Success(types.ArticleListResp{
		Total: total,
		List:  list,
	}), nil
}
