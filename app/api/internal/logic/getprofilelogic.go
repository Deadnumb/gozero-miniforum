package logic

import (
	"context"
	"encoding/json"

	"ZeroExample/app/api/internal/svc"
	"ZeroExample/app/api/internal/types"
	"ZeroExample/app/rpc/profile/profile"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProfileLogic {
	return &GetProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetProfileLogic) GetProfile() (resp *types.ProfileResp, err error) {
	userId, _ := l.ctx.Value("userId").(json.Number)
	uid, _ := userId.Int64()

	rpcResp, err := l.svcCtx.ProfileRpc.GetProfile(l.ctx, &profile.GetProfileReq{
		UserId: uid,
	})
	if err != nil {
		return nil, err
	}

	return &types.ProfileResp{
		Id:       rpcResp.Id,
		UserId:   rpcResp.UserId,
		Bio:      rpcResp.Bio,
		Location: rpcResp.Location,
		Website:  rpcResp.Website,
		Birthday: rpcResp.Birthday,
	}, nil
}
