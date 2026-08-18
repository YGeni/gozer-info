// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"gozero-info/admin/internal/biz"
	"gozero-info/admin/internal/model/gorm"
	"gozero-info/admin/internal/svc"
	"gozero-info/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangePasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChangePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangePasswordLogic {
	return &ChangePasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangePasswordLogic) ChangePassword(req *types.ChangePasswordReq) (resp *types.CommonResponse, err error) {
	// 判断传过来的account和password是否为空
	if req.Account == "" || req.Password == "" {
		return biz.Error(biz.NotNull), nil
	}

	// 登录用户直接按 account 比对更新密码，无需再查一次用户
	hash := sha256.Sum256([]byte("gozero-info-salt:" + req.Password))
	result := l.svcCtx.DB.Model(&gorm.User{}).Where("account = ?", req.Account).Update("password", hex.EncodeToString(hash[:]))
	if result.Error != nil {
		logx.Errorf("修改密码失败: %v", result.Error)
		return biz.Error(biz.DBError), nil
	}
	if result.RowsAffected == 0 {
		return biz.Error(biz.UserNotExist), nil
	}
	logx.Infof("用户修改密码成功: account=%s", req.Account)
	return biz.Success(nil, "修改密码成功"), nil
}
