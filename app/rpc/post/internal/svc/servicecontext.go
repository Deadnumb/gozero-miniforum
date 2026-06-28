package svc

import (
	"ZeroExample/app/rpc/post/internal/config"
	"ZeroExample/app/rpc/post/model"
	"ZeroExample/app/rpc/score/scoreclient"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config      config.Config
	PostModel   model.PostModel
	ScoreClient scoreclient.Score
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:    c,
		PostModel: model.NewPostModel(sqlx.NewMysql(c.Mysql.DataSource)),
		ScoreClient: scoreclient.NewScore(zrpc.MustNewClient(c.ScoreRpc)),
	}
}
