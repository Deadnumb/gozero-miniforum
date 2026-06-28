package svc

import (
	"ZeroExample/app/rpc/profile/internal/config"
	"ZeroExample/app/rpc/profile/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config       config.Config
	ProfileModel model.ProfileModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:       c,
		ProfileModel: model.NewProfileModel(sqlx.NewMysql(c.Mysql.DataSource)),
	}
}
