package logic

import (
	"context"

	"ZeroExample/app/rpc/score/internal/svc"
	"ZeroExample/app/rpc/score/score"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetScoreLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetScoreLogic {
	return &GetScoreLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetScoreLogic) GetScore(in *score.GetScoreReq) (*score.GetScoreResp, error) {
	s, err := l.svcCtx.ScoreModel.FindOneByUserId(l.ctx, in.UserId)
	if err != nil {
		return &score.GetScoreResp{Score: 0}, nil
	}
	return &score.GetScoreResp{Score: s.Score}, nil
}
