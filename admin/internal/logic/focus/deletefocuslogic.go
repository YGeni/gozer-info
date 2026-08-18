// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package focus

import (
	"context"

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
	// todo: add your logic here and delete this line

	return
}
