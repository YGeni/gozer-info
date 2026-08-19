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

type CreateArticleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateArticleLogic {
	return &CreateArticleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateArticleLogic) CreateArticle(req *types.ArticleCreateReq) (resp *types.CommonResponse, err error) {
	// todo: add your logic here and delete this line
	if req.Title == "" || req.Content == "" || req.Pic == "" || req.Description == "" {
		return biz.Error(biz.ArticleIsNull), nil
	}
	article := &types.ArticleCreateReq{
		Title:       req.Title,
		Description: req.Description,
		Pic:         req.Pic,
		Content:     req.Content,
	}
	l.svcCtx.DB.Create(article)

	return biz.Success(&article), nil
}
