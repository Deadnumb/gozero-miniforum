package svc

import (
	"ZeroExample/app/rpc/score/internal/config"
	"ZeroExample/app/rpc/score/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config     config.Config
	ScoreModel model.ScoreModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:     c,
		ScoreModel: model.NewScoreModel(sqlx.NewMysql(c.Mysql.DataSource)),
	}
}
