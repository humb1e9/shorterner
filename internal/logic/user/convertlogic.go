// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"

	"shorterner/internal/model"
	"shorterner/internal/svc"
	"shorterner/internal/types"
	"shorterner/internal/utils"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConvertLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConvertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConvertLogic {
	return &ConvertLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConvertLogic) Convert(req *types.ConvertRequest) (resp *types.ConvertResponse, err error) {
	if err := l.svcCtx.Validate.Struct(req); err != nil {
		return nil, err
	}
	if err := utils.Detect(l.ctx, req.LongUrl); err != nil {
		return nil, err
	}

	sum := md5.Sum([]byte(req.LongUrl))
	md5Str := hex.EncodeToString(sum[:])

	result, err := l.svcCtx.UrlmapModel.FindOneByMd5(l.ctx, md5Str)
	if err == nil {
		if l.svcCtx.Bloom != nil {
			if bloomErr := l.svcCtx.Bloom.AddCtx(l.ctx, []byte(result.Surl)); bloomErr != nil {
				l.Errorf("failed to warm bloom for short url %s: %v", result.Surl, bloomErr)
			}
		}

		return &types.ConvertResponse{ShortUrl: result.Surl}, nil
	}
	if !errors.Is(err, model.ErrNotFound) {
		return nil, err
	}

	seqResult, err := l.svcCtx.SequenceModel.Replace(l.ctx, &model.Sequence{
		Stub: "1",
	})
	if err != nil {
		return nil, err
	}

	id, err := seqResult.LastInsertId()
	if err != nil {
		return nil, err
	}

	surl := utils.EncodeBase62(uint64(id))

	userId, err := utils.ClaimToInt64(l.ctx.Value("userId"))
	if err != nil {
		return nil, err
	}
	_, err = l.svcCtx.UrlmapModel.Insert(l.ctx, &model.Urlmap{
		UserId: uint64(userId),
		Lurl:   req.LongUrl,
		Surl:   surl,
		Md5:    md5Str,
	})
	if err != nil {
		return nil, err
	}

	if l.svcCtx.Bloom != nil {
		if bloomErr := l.svcCtx.Bloom.AddCtx(l.ctx, []byte(surl)); bloomErr != nil {
			l.Errorf("failed to add short url %s to bloom: %v", surl, bloomErr)
		}
	}

	return &types.ConvertResponse{ShortUrl: surl}, nil
}
