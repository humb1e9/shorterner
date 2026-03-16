// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"shorterner/internal/model"
	"shorterner/internal/svc"
	"shorterner/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type UpdateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateUserLogic) UpdateUser(req *types.UpdateUserRequest) (*types.UpdateUserResponse, error) {
	userId, err := l.ctx.Value("userId").(json.Number).Int64()
	if err != nil {
		return nil, err
	}

	user, err := l.svcCtx.UsersModel.FindOne(l.ctx, uint64(userId))
	if err != nil {
		return nil, err
	}

	username := strings.TrimSpace(req.Username)
	email := strings.TrimSpace(req.Email)
	password := strings.TrimSpace(req.Password)

	if username != "" && username != user.Username {
		exists, err := l.svcCtx.UsersModel.FindOneByUsername(l.ctx, username)
		switch {
		case err == nil && exists.Id != user.Id:
			return nil, errors.New("username already exists")
		case err != nil && !errors.Is(err, model.ErrNotFound):
			return nil, err
		}
		user.Username = username
	}

	if email != "" && email != user.Email {
		exists, err := l.svcCtx.UsersModel.FindOneByEmail(l.ctx, email)
		switch {
		case err == nil && exists.Id != user.Id:
			return nil, errors.New("email already exists")
		case err != nil && !errors.Is(err, model.ErrNotFound):
			return nil, err
		}
		user.Email = email
	}

	if password != "" {
		hashpwd, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = string(hashpwd)
	}

	if err := l.svcCtx.UsersModel.Update(l.ctx, user); err != nil {
		return nil, err
	}

	return &types.UpdateUserResponse{
		Success: true,
		Message: "update success",
	}, nil
}
