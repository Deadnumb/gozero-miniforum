package logic

import (
	"context"

	"ZeroExample/app/rpc/profile/internal/svc"
	"ZeroExample/app/rpc/profile/profile"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProfileLogic {
	return &GetProfileLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetProfileLogic) GetProfile(in *profile.GetProfileReq) (*profile.ProfileResp, error) {
	p, err := l.svcCtx.ProfileModel.FindOneByUserId(l.ctx, in.UserId)
	if err != nil {
		return nil, err
	}

	birthday := ""
	if p.Birthday.Valid {
		birthday = p.Birthday.Time.Format("2006-01-02")
	}

	return &profile.ProfileResp{
		Id:       p.Id,
		UserId:   p.UserId,
		Bio:      p.Bio,
		Location: p.Location,
		Website:  p.Website,
		Birthday: birthday,
	}, nil
}
