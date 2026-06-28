package logic

import (
	"context"

	"ZeroExample/app/rpc/user/internal/svc"
	"ZeroExample/app/rpc/user/model"
	"ZeroExample/app/rpc/user/user"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *user.RegisterReq) (*user.RegisterResp, error) {
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	nickname := in.Nickname
	if nickname == "" {
		nickname = in.Username
	}

	result, err := l.svcCtx.UserModel.Insert(l.ctx, &model.User{
		Username: in.Username,
		Password: string(hashedPwd),
		Nickname: nickname,
		Email:    in.Email,
	})
	if err != nil {
		return nil, err
	}

	userId, _ := result.LastInsertId()

	return &user.RegisterResp{
		Id:       userId,
		Username: in.Username,
		Nickname: nickname,
	}, nil
}
