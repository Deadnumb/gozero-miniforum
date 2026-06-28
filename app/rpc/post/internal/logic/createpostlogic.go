package logic

import (
	"context"
	"database/sql"

	"ZeroExample/app/rpc/post/internal/svc"
	"ZeroExample/app/rpc/post/model"
	"ZeroExample/app/rpc/post/post"
	"ZeroExample/app/rpc/score/score"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePostLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePostLogic {
	return &CreatePostLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreatePostLogic) CreatePost(in *post.CreatePostReq) (*post.PostResp, error) {
	result, err := l.svcCtx.PostModel.Insert(l.ctx, &model.Post{
		UserId:  in.UserId,
		Title:   in.Title,
		Content: sql.NullString{String: in.Content, Valid: in.Content != ""},
	})
	if err != nil {
		return nil, err
	}

	postId, _ := result.LastInsertId()

	// 微服务间通信：调用 score-rpc 加 1 分
	_, err = l.svcCtx.ScoreClient.AddScore(l.ctx, &score.AddScoreReq{
		UserId: in.UserId,
		Score:  1,
	})
	if err != nil {
		logx.Errorf("add score failed: %v", err)
	}

	return &post.PostResp{
		Id:        postId,
		UserId:    in.UserId,
		Title:     in.Title,
		Content:   in.Content,
		CreatedAt: "just now",
	}, nil
}
