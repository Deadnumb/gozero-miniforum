package logic

import (
	"context"
	"encoding/json"

	"ZeroExample/app/api/internal/svc"
	"ZeroExample/app/api/internal/types"
	"ZeroExample/app/rpc/post/post"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePostLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePostLogic {
	return &CreatePostLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreatePostLogic) CreatePost(req *types.CreatePostReq) (resp *types.PostResp, err error) {
	userId, _ := l.ctx.Value("userId").(json.Number)
	uid, _ := userId.Int64()

	rpcResp, err := l.svcCtx.PostRpc.CreatePost(l.ctx, &post.CreatePostReq{
		UserId:  uid,
		Title:   req.Title,
		Content: req.Content,
	})
	if err != nil {
		return nil, err
	}

	return &types.PostResp{
		Id:        rpcResp.Id,
		UserId:    rpcResp.UserId,
		Title:     rpcResp.Title,
		Content:   rpcResp.Content,
		CreatedAt: rpcResp.CreatedAt,
	}, nil
}
