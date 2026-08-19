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

type ListFocusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListFocusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListFocusLogic {
	return &ListFocusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ListFocus 返回全部轮播图，按 position 升序（前台轮播展示）
func (l *ListFocusLogic) ListFocus() (resp *types.CommonResponse, err error) {
	var list []*model.Focus
	if err := l.svcCtx.DB.Model(&model.Focus{}).
		Order("position asc, id desc").
		Find(&list).Error; err != nil {
		logx.Errorf("查询轮播图列表失败: %v", err)
		return biz.Error(biz.SystemError), nil
	}

	result := types.FocusListResp{
		List: make([]*types.FocusItem, 0, len(list)),
	}
	for _, f := range list {
		result.List = append(result.List, &types.FocusItem{
			Id:       int64(f.ID),
			Title:    f.Title,
			Pic:      f.Pic,
			Link:     f.Link,
			Position: f.Position,
		})
	}

	return biz.Success(result), nil
}
