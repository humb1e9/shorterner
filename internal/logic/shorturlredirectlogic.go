// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"errors"
	"fmt"

	"shorterner/internal/model"
	"shorterner/internal/svc"
	"shorterner/internal/types"
	"shorterner/internal/utils"

	"github.com/zeromicro/go-zero/core/limit"
	"github.com/zeromicro/go-zero/core/logx"
)

var (
	ErrIPBlocked        = errors.New("ip blocked")
	ErrTooManyRequests  = errors.New("too many requests")
	ErrShortURLNotFound = errors.New("short url not found")
)

const shortURLBlockTTLSeconds = 600

type ShortUrlRedirectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShortUrlRedirectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShortUrlRedirectLogic {
	return &ShortUrlRedirectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ShortUrlRedirectLogic) ShortUrlRedirect(req *types.ShortUrlRedirectRequest) (string, error) {
	ip, ok := utils.ClientIPFromContext(l.ctx)
	if !ok {
		return "", errors.New("client ip not found")
	}

	blocked, err := l.isBlockedIP(ip)
	if err != nil {
		return "", err
	}
	if blocked {
		return "", ErrIPBlocked
	}

	if err := l.takeRequestQuota(ip); err != nil {
		return "", err
	}

	if l.svcCtx.Bloom != nil {
		exist, err := l.svcCtx.Bloom.Exists([]byte(req.ShortUrl))
		if err != nil {
			return "", err
		}
		if !exist {
			if err := l.recordMiss(ip); err != nil {
				return "", err
			}
			return "", ErrShortURLNotFound
		}
	}

	resp, err := l.svcCtx.UrlmapModel.FindOneBySurl(l.ctx, req.ShortUrl)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			if missErr := l.recordMiss(ip); missErr != nil {
				return "", missErr
			}
			return "", ErrShortURLNotFound
		}
		return "", err
	}

	return resp.Lurl, nil
}

func (l *ShortUrlRedirectLogic) isBlockedIP(ip string) (bool, error) {
	if l.svcCtx.Redis == nil {
		return false, nil
	}

	return l.svcCtx.Redis.ExistsCtx(l.ctx, shortURLBlockKey(ip))
}

func (l *ShortUrlRedirectLogic) takeRequestQuota(ip string) error {
	if l.svcCtx.GetUrlLimter == nil {
		return nil
	}

	code, err := l.svcCtx.GetUrlLimter.Take(ip)
	if err != nil {
		return err
	}
	if code == limit.HitQuota || code == limit.OverQuota {
		return ErrTooManyRequests
	}

	return nil
}

func (l *ShortUrlRedirectLogic) recordMiss(ip string) error {
	if l.svcCtx.GetUrlFailLimter == nil {
		return nil
	}

	code, err := l.svcCtx.GetUrlFailLimter.Take(ip)
	if err != nil {
		return err
	}
	if code != limit.HitQuota && code != limit.OverQuota {
		return nil
	}

	if l.svcCtx.Redis == nil {
		return ErrTooManyRequests
	}

	if err := l.svcCtx.Redis.SetexCtx(l.ctx, shortURLBlockKey(ip), "1", shortURLBlockTTLSeconds); err != nil {
		return err
	}

	return ErrIPBlocked
}

func shortURLBlockKey(ip string) string {
	return fmt.Sprintf("shorturl:block:%s", ip)
}
