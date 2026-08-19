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

type UpdateFocusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateFocusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateFocusLogic {
	return &UpdateFocusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateFocusLogic) UpdateFocus(req *types.FocusUpdateReq) (resp *types.CommonResponse, err error) {
	if req.Title == "" || req.Pic == "" {
		return biz.Error(biz.ParamError), nil
	}
	// 先确认记录存在
	var exists int64
	if err := l.svcCtx.DB.Model(&model.Focus{}).Where("id = ?", req.Id).Count(&exists).Error; err != nil {
		logx.Errorf("检查轮播图失败: id=%d, err=%v", req.Id, err)
		return biz.Error(biz.SystemError), nil
	}
	if exists == 0 {
		return biz.Error(biz.DataNotExist), nil
	}

	updates := map[string]interface{}{
		"title":    req.Title,
		"pic":      req.Pic,
		"link":     req.Link,
		"position": req.Position,
	}
	if err := l.svcCtx.DB.Model(&model.Focus{}).Where("id = ?", req.Id).Updates(updates).Error; err != nil {
		logx.Errorf("更新轮播图失败: id=%d, err=%v", req.Id, err)
		return biz.Error(biz.SystemError), nil
	}

	return biz.Success(nil, "更新成功"), nil
}
