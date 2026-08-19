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

type GetFocusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFocusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFocusLogic {
	return &GetFocusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFocusLogic) GetFocus(req *types.IdReq) (resp *types.CommonResponse, err error) {
	var focus model.Focus
	if err := l.svcCtx.DB.First(&focus, req.Id).Error; err != nil {
		logx.Errorf("查询轮播图失败: id=%d, err=%v", req.Id, err)
		return biz.Error(biz.DataNotExist), nil
	}

	return biz.Success(&focus), nil
}
