package logic

import (
	"context"

	"ZeroExample/app/api/internal/svc"
	"ZeroExample/app/api/internal/types"
	"ZeroExample/app/rpc/post/post"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPostLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPostLogic {
	return &ListPostLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListPostLogic) ListPost(req *types.ListPostReq) (resp *types.ListPostResp, err error) {
	rpcResp, err := l.svcCtx.PostRpc.ListPost(l.ctx, &post.ListPostReq{
		Page: int64(req.Page),
		Size: int64(req.Size),
	})
	if err != nil {
		return nil, err
	}

	var list []types.PostResp
	for _, p := range rpcResp.List {
		list = append(list, types.PostResp{
			Id:        p.Id,
			UserId:    p.UserId,
			Title:     p.Title,
			Content:   p.Content,
			CreatedAt: p.CreatedAt,
		})
	}

	return &types.ListPostResp{
		Total: rpcResp.Total,
		List:  list,
	}, nil
}
