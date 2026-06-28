package logic

import (
	"context"

	"ZeroExample/app/rpc/score/internal/svc"
	"ZeroExample/app/rpc/score/model"
	"ZeroExample/app/rpc/score/score"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddScoreLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddScoreLogic {
	return &AddScoreLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AddScoreLogic) AddScore(in *score.AddScoreReq) (*score.AddScoreResp, error) {
	s, err := l.svcCtx.ScoreModel.FindOneByUserId(l.ctx, in.UserId)
	if err != nil && err != model.ErrNotFound {
		return nil, err
	}

	if s != nil {
		s.Score += in.Score
		err = l.svcCtx.ScoreModel.Update(l.ctx, s)
	} else {
		_, err = l.svcCtx.ScoreModel.Insert(l.ctx, &model.Score{
			UserId: in.UserId,
			Score:  in.Score,
		})
	}
	if err != nil {
		return nil, err
	}

	return &score.AddScoreResp{}, nil
}
