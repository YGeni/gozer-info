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

type GetArticleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleLogic {
	return &GetArticleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetArticleLogic) GetArticle(req *types.IdReq) (resp *types.CommonResponse, err error) {
	// todo: add your logic here and delete this line
	if req.Id == 0 {
		return biz.Error(biz.ArticleIsNull), nil
	}
	article := &types.ArticleCreateReq{}
	l.svcCtx.DB.First(article, req.Id)

	return biz.Success(article), nil
}
