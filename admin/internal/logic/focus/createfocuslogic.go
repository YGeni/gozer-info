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

type CreateFocusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateFocusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateFocusLogic {
	return &CreateFocusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateFocusLogic) CreateFocus(req *types.FocusCreateReq) (resp *types.CommonResponse, err error) {
	if req.Title == "" || req.Pic == "" {
		return biz.Error(biz.ParamError), nil
	}
	focus := &model.Focus{
		Title:    req.Title,
		Pic:      req.Pic,
		Link:     req.Link,
		Position: req.Position,
	}
	if err := l.svcCtx.DB.Create(focus).Error; err != nil {
		logx.Errorf("新增轮播图失败: %v", err)
		return biz.Error(biz.SystemError), nil
	}

	return biz.Success(focus), nil
}
