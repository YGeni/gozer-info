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

type DeleteArticleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteArticleLogic {
	return &DeleteArticleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteArticleLogic) DeleteArticle(req *types.IdReq) (resp *types.CommonResponse, err error) {
	// todo: add your logic here and delete this line
	if req.Id == 0 {
		return biz.Error(biz.ArticleDeleteError), nil
	}
	l.svcCtx.DB.Delete(&types.ArticleCreateReq{}, req.Id)

	return biz.Success("删除文件成功"), nil
}
