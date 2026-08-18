// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"gozero-info/admin/internal/biz"
	model "gozero-info/admin/internal/model/gorm"
	"gozero-info/admin/internal/svc"
	"gozero-info/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.CommonResponse, err error) {
	// 校验必填参数
	if req.Account == "" || req.Password == "" {
		return biz.Error(biz.NotNull), nil
	}

	// 查询用户（用 account 作为登录账号）
	var user model.User
	if l.svcCtx.DB == nil {
		logx.Errorf("DB is nil")
		return biz.Error(biz.DBError), nil
	}
	if err := l.svcCtx.DB.Where("account = ?", req.Account).First(&user).Error; err != nil {
		logx.Errorf("查询用户失败: %v", err)
		return biz.Error(biz.FindError), nil
	}

	// 校验密码（加盐 SHA-256，与注册逻辑保持一致）
	hash := sha256.Sum256([]byte("gozero-info-salt:" + req.Password))
	if hex.EncodeToString(hash[:]) != user.Password {
		return biz.Error(biz.PasswordError), nil
	}

	// 签发 token（占位实现：基于账号+时间戳哈希；正式项目建议接入 go-zero JWT）
	raw := fmt.Sprintf("%d-%s", time.Now().UnixNano(), user.Account)
	tokenHash := sha256.Sum256([]byte(raw))
	token := hex.EncodeToString(tokenHash[:])

	logx.Infof("用户登录成功: account=%s, username=%s, id=%d", user.Account, user.Username, user.ID)
	return biz.Success(&types.LoginRespData{Token: token, Account: user.Account, Username: user.Username}, "登录成功"), nil
}
