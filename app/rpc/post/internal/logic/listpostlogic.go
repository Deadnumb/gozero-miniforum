package logic

import (
	"context"

	"ZeroExample/app/rpc/post/internal/svc"
	"ZeroExample/app/rpc/post/post"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPostLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPostLogic {
	return &ListPostLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListPostLogic) ListPost(in *post.ListPostReq) (*post.ListPostResp, error) {
	page := in.Page
	if page < 1 {
		page = 1
	}
	size := in.Size
	if size < 1 {
		size = 10
	}
	offset := int((page - 1) * size)

	posts, total, err := l.svcCtx.PostModel.FindByPage(l.ctx, offset, int(size))
	if err != nil {
		return nil, err
	}

	var list []*post.PostResp
	for _, p := range posts {
		content := ""
		if p.Content.Valid {
			content = p.Content.String
		}
		list = append(list, &post.PostResp{
			Id:        p.Id,
			UserId:    p.UserId,
			Title:     p.Title,
			Content:   content,
			CreatedAt: p.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &post.ListPostResp{
		Total: total,
		List:  list,
	}, nil
}
