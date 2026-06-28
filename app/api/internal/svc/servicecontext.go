package svc

import (
	"ZeroExample/app/api/internal/config"
	"ZeroExample/app/rpc/post/postclient"
	"ZeroExample/app/rpc/profile/profileclient"
	"ZeroExample/app/rpc/score/scoreclient"
	"ZeroExample/app/rpc/user/userclient"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config     config.Config
	UserRpc    userclient.User
	ProfileRpc profileclient.Profile
	PostRpc    postclient.Post
	ScoreRpc   scoreclient.Score
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:     c,
		UserRpc:    userclient.NewUser(zrpc.MustNewClient(c.UserRpc)),
		ProfileRpc: profileclient.NewProfile(zrpc.MustNewClient(c.ProfileRpc)),
		PostRpc:    postclient.NewPost(zrpc.MustNewClient(c.PostRpc)),
		ScoreRpc:   scoreclient.NewScore(zrpc.MustNewClient(c.ScoreRpc)),
	}
}
