// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"context"
	"errors"
	"time"

	"shorterner/internal/svc"
	"shorterner/internal/types"
	"shorterner/internal/utils"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
)

type LogOutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLogOutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogOutLogic {
	return &LogOutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LogOutLogic) LogOut(token string) (resp *types.LogoutResponse, err error) {
	if l.svcCtx.Redis == nil {
		return nil, errors.New("redis is not configured")
	}

	jwtToken, err := utils.ParseJwtToken(token, l.svcCtx.Config.Auth.AccessSecret)
	if err != nil {
		return nil, errors.New("invalid token")
	}

	claims, ok := jwtToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	user_id, err := utils.ClaimToInt64(claims["userId"])
	if err != nil {
		return nil, err
	}
	username := claims["username"].(string)

	jtiValue, ok := claims["jti"].(string)
	if !ok || jtiValue == "" {
		return nil, errors.New("jti not found in token")
	}

	expUnix, err := utils.ClaimToInt64(claims["exp"])
	if err != nil {
		return nil, err
	}

	ttl := int(time.Until(time.Unix(expUnix, 0)).Seconds())
	if ttl <= 0 {
		return &types.LogoutResponse{
			Success: true,
			Message: "token already expired",
		}, nil
	}

	key := "auth:blacklist:jti:" + jtiValue
	if err := l.svcCtx.Redis.SetexCtx(l.ctx, key, "1", ttl); err != nil {
		return nil, err
	}

	return &types.LogoutResponse{
		UserId:   user_id,
		Username: username,
		Success:  true,
		Message:  "logout success",
	}, nil
}
