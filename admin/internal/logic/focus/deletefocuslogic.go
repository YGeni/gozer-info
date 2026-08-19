// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package focus

import (
	"context"

	"gozero-info/admin/internal/biz"
	model "gozero-info/admin/internal/model/gorm"
	"gozero-info/admin/internal/svc"
	"gozero-info/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteFocusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteFocusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteFocusLogic {
	return &DeleteFocusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteFocusLogic) DeleteFocus(req *types.IdReq) (resp *types.CommonResponse, err error) {
	result := l.svcCtx.DB.Delete(&model.Focus{}, req.Id)
	if result.Error != nil {
		logx.Errorf("删除轮播图失败: id=%d, err=%v", req.Id, result.Error)
		return biz.Error(biz.SystemError), nil
	}
	if result.RowsAffected == 0 {
		return biz.Error(biz.DataNotExist), nil
	}

	return biz.Success(nil, "删除成功"), nil
}
