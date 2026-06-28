package logic

import (
	"context"
	"encoding/json"

	"ZeroExample/app/api/internal/svc"
	"ZeroExample/app/api/internal/types"
	"ZeroExample/app/rpc/profile/profile"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateProfileLogic) UpdateProfile(req *types.UpdateProfileReq) (resp *types.UpdateProfileResp, err error) {
	userId, _ := l.ctx.Value("userId").(json.Number)
	uid, _ := userId.Int64()

	_, err = l.svcCtx.ProfileRpc.UpdateProfile(l.ctx, &profile.UpdateProfileReq{
		UserId:   uid,
		Bio:      req.Bio,
		Location: req.Location,
		Website:  req.Website,
		Birthday: req.Birthday,
	})
	if err != nil {
		return nil, err
	}

	return &types.UpdateProfileResp{Ok: true}, nil
}
