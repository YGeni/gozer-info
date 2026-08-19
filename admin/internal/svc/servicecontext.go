// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"gozero-info/admin/internal/config"
	model "gozero-info/admin/internal/model/gorm"
	"gozero-info/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	//数据库连接
	DB *gorm.DB
}

func NewServiceContext(c config.Config) *ServiceContext {
	//初始化数据库连接
	dbClient, err := gorm.Open(mysql.Open(c.Mysql.DataSource), &gorm.Config{})
	if err != nil {
		logx.Error(err)
		return nil
	}

	// 自动迁移建表
	if err := dbClient.AutoMigrate(&model.User{}, &types.ArticleCreateReq{}, &model.Focus{}); err != nil {
		logx.Error(err)
		return nil
	}

	// 初始化管理员：系统中没有管理员时，将最早注册的用户设为管理员
	// （保证已有老用户升级后仍能管理后台，新用户注册默认是普通用户）
	var adminCount int64
	if err := dbClient.Model(&model.User{}).Where("role = ?", "admin").Count(&adminCount).Error; err != nil {
		logx.Error(err)
		return nil
	}
	if adminCount == 0 {
		var firstUser model.User
		if err := dbClient.Model(&model.User{}).Order("id asc").First(&firstUser).Error; err == nil {
			if err := dbClient.Model(&firstUser).Update("role", "admin").Error; err != nil {
				logx.Error(err)
				return nil
			}
			logx.Infof("已将用户 %s(id=%d) 初始化为管理员", firstUser.Account, firstUser.ID)
		}
	}

	return &ServiceContext{
		Config: c,
		DB:     dbClient,
	}
}
