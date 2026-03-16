// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"errors"
	"strings"

	"shorterner/internal/model"
	"shorterner/internal/svc"
	"shorterner/internal/types"
	"shorterner/internal/utils"

	"github.com/zeromicro/go-zero/core/limit"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginRequest) (*types.LoginResponse, error) {

	username := strings.TrimSpace(req.Username)
	password := strings.TrimSpace(req.Password)

	if username == "" || password == "" {
		return nil, status.Error(codes.InvalidArgument, "username and password are required")
	}

	u, err := l.svcCtx.UsersModel.FindOneByUsername(l.ctx, username)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, status.Error(codes.Unauthenticated, "invalid username or password")
		}
		return nil, err
	}
	if u.Status != 1 {
		return nil, status.Error(codes.PermissionDenied, "user is disabled")
	}

	ip, ok := utils.ClientIPFromContext(l.ctx)
	if !ok {
		return nil, errors.New("client ip not found")
	}
	pairKey := ip + ":" + req.Username
	code, err := l.svcCtx.LoginLimiter.Take(pairKey)
	if err != nil {
		return nil, errors.New("redis limit error ")
	} else {
		if code == limit.OverQuota || code == limit.HitQuota {
			// 被限流了，直接返回错误
			return nil, errors.New("登录尝试过于频繁，请稍后再试")
		}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		// 登录失败
		code, err := l.svcCtx.LoginFailLimiter.Take(req.Username) //login:username //从code判断是否超过次数 没有就+1 超过就报警
		if err != nil {
			return nil, errors.New("redis limit error ")
		} else {
			if code == limit.OverQuota || code == limit.HitQuota {
				return nil, errors.New("登录尝试过于频繁， 请稍后再试")
			}
		}
		return nil, status.Error(codes.Unauthenticated, "invalid username or password")
	}

	token, err := utils.GenerateAccessToken(l.svcCtx.Config.Auth.AccessSecret, l.svcCtx.Config.Auth.AccessExpire, u.Id, u.Username)
	if err != nil {
		return nil, err
	}

	l.svcCtx.Redis.Del("login:" + req.Username)

	return &types.LoginResponse{
		UserId:  int64(u.Id),
		Token:   token,
		Message: "login success",
	}, nil
}
