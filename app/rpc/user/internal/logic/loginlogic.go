package logic

import (
	"context"
	"errors"
	"time"

	"ZeroExample/app/rpc/user/internal/svc"
	"ZeroExample/app/rpc/user/user"

	"github.com/golang-jwt/jwt/v5"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginLogic) Login(in *user.LoginReq) (*user.LoginResp, error) {
	u, err := l.svcCtx.UserModel.FindOneByUsername(l.ctx, in.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(in.Password))
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	now := time.Now().Unix()
	expire := l.svcCtx.Config.JwtAuth.AccessExpire

	claims := jwt.MapClaims{
		"exp":    now + expire,
		"iat":    now,
		"userId": u.Id,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(l.svcCtx.Config.JwtAuth.AccessSecret))
	if err != nil {
		return nil, err
	}

	return &user.LoginResp{
		Id:       u.Id,
		Username: u.Username,
		Nickname: u.Nickname,
		Token:    tokenStr,
	}, nil
}
