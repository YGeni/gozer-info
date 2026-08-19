// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"gozero-info/admin/internal/biz"
	model "gozero-info/admin/internal/model/gorm"
	"gozero-info/admin/internal/svc"
	"gozero-info/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateUserLogic {
	return &CreateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateUserLogic) CreateUser(req *types.UserCreateReq) (resp *types.CommonResponse, err error) {
	// 校验必填参数
	if req.Account == "" || req.Username == "" || req.Password == "" {
		return biz.Error(biz.NewError(10008, "账号、昵称和密码不能为空")), nil
	}

	// 检查账号是否已存在（account 唯一）
	var count int64
	if err := l.svcCtx.DB.Model(&model.User{}).Where("account = ?", req.Account).Count(&count).Error; err != nil {
		logx.Errorf("查询用户失败: %v", err)
		return biz.Error(biz.FindError), nil
	}
	if count > 0 {
		return biz.Error(biz.UserExist), nil
	}

	// 密码加盐哈希，避免明文存储
	hash := sha256.Sum256([]byte("gozero-info-salt:" + req.Password))

	// 角色：系统第一个注册的用户自动成为管理员，其余均为普通用户
	role := model.RoleUser
	var total int64
	if err := l.svcCtx.DB.Model(&model.User{}).Count(&total).Error; err != nil {
		logx.Errorf("查询用户总数失败: %v", err)
		return biz.Error(biz.SystemError), nil
	}
	if total == 0 {
		role = model.RoleAdmin
	}

	user := &model.User{
		Account:  req.Account,
		Username: req.Username,
		Password: hex.EncodeToString(hash[:]),
		Role:     role,
	}

	if err := l.svcCtx.DB.Create(user).Error; err != nil {
		logx.Errorf("创建用户失败: %v", err)
		return biz.Error(biz.RegisterFail), nil
	}

	logx.Infof("用户注册成功: account=%s, username=%s, id=%d", user.Account, user.Username, user.ID)
	return biz.Success(user), nil
}
