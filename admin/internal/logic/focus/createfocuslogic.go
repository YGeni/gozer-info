// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package focus

import (
	"context"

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
	// todo: add your logic here and delete this line

	return
}
