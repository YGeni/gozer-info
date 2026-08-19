// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"gozero-info/admin/internal/biz"
	model "gozero-info/admin/internal/model/gorm"
	"gozero-info/admin/internal/svc"
	"gozero-info/admin/internal/types"

	"github.com/golang-jwt/jwt/v4"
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

	// 签发 JWT，携带用户身份与角色
	claims := jwt.MapClaims{
		"uid":      user.ID,
		"account":  user.Account,
		"username": user.Username,
		"role":     user.Role,
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(time.Duration(l.svcCtx.Config.Auth.AccessExpire) * time.Second).Unix(),
	}
	tokenStr, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(l.svcCtx.Config.Auth.AccessSecret))
	if err != nil {
		logx.Errorf("签发 token 失败: %v", err)
		return biz.Error(biz.SystemError), nil
	}

	logx.Infof("用户登录成功: account=%s, username=%s, id=%d, role=%s", user.Account, user.Username, user.ID, user.Role)

	return biz.Success(&types.LoginRespData{
		Token:    tokenStr,
		Account:  user.Account,
		Username: user.Username,
		Role:     user.Role,
	}, "登录成功"), nil
}
