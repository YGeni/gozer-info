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

type UpdateArticleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateArticleLogic {
	return &UpdateArticleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateArticleLogic) UpdateArticle(req *types.ArticleCreateReq) (resp *types.CommonResponse, err error) {
	// todo: add your logic here and delete this line
	if req.Id == 0 {
		return biz.Error(biz.ArticleUpdateError), nil
	}
	if req.Title == "" || req.Content == "" || req.Pic == "" || req.Description == "" {
		return biz.Error(biz.ArticleIsNull), nil
	}
	l.svcCtx.DB.Model(&types.ArticleCreateReq{}).Where("id = ?", req.Id).Updates(map[string]interface{}{
		"title":       req.Title,
		"description": req.Description,
		"pic":         req.Pic,
		"content":     req.Content,
	})

	return biz.Success("更新文章成功"), nil
}
