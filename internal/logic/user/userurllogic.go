// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"context"
	"encoding/json"

	"shorterner/internal/svc"
	"shorterner/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserUrlLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserUrlLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserUrlLogic {
	return &UserUrlLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserUrlLogic) UserUrl() (resp *types.UserUrlResponse, err error) {
	// todo: add your logic here and delete this line
	userId, err := l.ctx.Value("userId").(json.Number).Int64()
	if err != nil {
		return nil, err
	}

	if _, ok := l.ctx.Value("username").(string); !ok {
		return nil, err
	}

	urls, err := l.svcCtx.UrlmapModel.FindByUid(l.ctx, uint64(userId))
	if err != nil {
		return nil, err
	}

	urlmap := make(map[string]string, 20)
	for _, v := range urls {
		urlmap[v.Surl] = v.Lurl
	}

	return &types.UserUrlResponse{
		Urlmap: urlmap,
	}, nil
}
