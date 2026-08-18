// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"gozero-info/admin/internal/config"
	model "gozero-info/admin/internal/model/gorm"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	//数据库连接
	DB *gorm.DB
	//JWT认证
	Auth rest.RestConf
}

func NewServiceContext(c config.Config) *ServiceContext {
	//初始化数据库连接
	dbClient, err := gorm.Open(mysql.Open(c.Mysql.DataSource), &gorm.Config{})
	if err != nil {
		logx.Error(err)
		return nil
	}

	// 自动迁移建表
	if err := dbClient.AutoMigrate(&model.User{}); err != nil {
		logx.Error(err)
		return nil
	}

	return &ServiceContext{
		Config: c,
		DB:     dbClient,
		Auth:   c.Auth,
	}
}
