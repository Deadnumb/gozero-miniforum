package logic

import (
	"context"
	"database/sql"
	"time"

	"ZeroExample/app/rpc/profile/internal/svc"
	"ZeroExample/app/rpc/profile/model"
	"ZeroExample/app/rpc/profile/profile"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdateProfileLogic) UpdateProfile(in *profile.UpdateProfileReq) (*profile.UpdateProfileResp, error) {
	var birthday sql.NullTime
	if in.Birthday != "" {
		t, err := time.Parse("2006-01-02", in.Birthday)
		if err == nil {
			birthday = sql.NullTime{Time: t, Valid: true}
		}
	}

	p, err := l.svcCtx.ProfileModel.FindOneByUserId(l.ctx, in.UserId)
	if err != nil {
		// 不存在则创建
		_, err = l.svcCtx.ProfileModel.Insert(l.ctx, &model.Profile{
			UserId:   in.UserId,
			Bio:      in.Bio,
			Location: in.Location,
			Website:  in.Website,
			Birthday: birthday,
		})
		return &profile.UpdateProfileResp{Ok: true}, err
	}

	// 更新
	if in.Bio != "" {
		p.Bio = in.Bio
	}
	if in.Location != "" {
		p.Location = in.Location
	}
	if in.Website != "" {
		p.Website = in.Website
	}
	if in.Birthday != "" && birthday.Valid {
		p.Birthday = birthday
	}

	err = l.svcCtx.ProfileModel.Update(l.ctx, p)
	return &profile.UpdateProfileResp{Ok: true}, err
}
