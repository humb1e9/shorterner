// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"shorterner/internal/svc"
	"shorterner/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ShowUrlLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShowUrlLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShowUrlLogic {
	return &ShowUrlLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ShowUrlLogic) ShowUrl(req *types.ShowUrlRequest) (*types.ShowUrlResponse, error) {
	if exist, err := l.svcCtx.Bloom.Exists([]byte(req.ShortUrl)); err != nil {
		return nil, err
	} else if !exist {
	}

	resp, err := l.svcCtx.UrlmapModel.FindOneBySurl(l.ctx, req.ShortUrl)
	if err != nil {
		return nil, err
	}

	if err := l.svcCtx.Bloom.AddCtx(l.ctx, []byte(req.ShortUrl)); err != nil {
		return nil, err
	}

	return &types.ShowUrlResponse{LongUrl: resp.Lurl}, nil
}
