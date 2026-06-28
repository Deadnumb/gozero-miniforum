package logic

import (
	"context"
	"encoding/json"

	"ZeroExample/app/api/internal/svc"
	"ZeroExample/app/api/internal/types"
	"ZeroExample/app/rpc/score/score"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetScoreLogic {
	return &GetScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetScoreLogic) GetScore() (resp *types.ScoreResp, err error) {
	userId, _ := l.ctx.Value("userId").(json.Number)
	uid, _ := userId.Int64()

	rpcResp, err := l.svcCtx.ScoreRpc.GetScore(l.ctx, &score.GetScoreReq{
		UserId: uid,
	})
	if err != nil {
		return nil, err
	}

	return &types.ScoreResp{
		Score: rpcResp.Score,
	}, nil
}
