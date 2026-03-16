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

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterRequest) (*types.RegisterResponse, error) {
	username := strings.TrimSpace(req.Username)
	email := strings.TrimSpace(req.Email)
	password := strings.TrimSpace(req.Password)

	if username == "" || email == "" || password == "" {
		return nil, status.Error(codes.InvalidArgument, "username, email and password are required")
	}

	_, err := l.svcCtx.UsersModel.FindOneByUsername(l.ctx, username)
	switch {
	case err == nil:
		return nil, status.Error(codes.AlreadyExists, "username already exists")
	case !errors.Is(err, model.ErrNotFound):
		return nil, err
	}

	pwdHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	result, err := l.svcCtx.UsersModel.Insert(l.ctx, &model.Users{
		Username:     username,
		Email:        email,
		PasswordHash: string(pwdHash),
		Status:       1,
	})
	if err != nil {
		return nil, err
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &types.RegisterResponse{
		UserId:   userID,
		Username: username,
		Message:  "register success",
	}, nil
}
