// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"shorterner/internal/config"
	"shorterner/internal/middleware"
	"shorterner/internal/model"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/bloom"
	"github.com/zeromicro/go-zero/core/limit"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"
)

const (
	shortURLBloomKey  = "shorturl:bloom"
	shortURLBloomBits = 1 << 30
)

type ServiceContext struct {
	Config          config.Config
	Validate        *validator.Validate
	SequenceModel   model.SequenceModel
	UrlmapModel     model.UrlmapModel
	UsersModel      model.UsersModel
	Redis           *redis.Redis
	Bloom           *bloom.Filter
	CheckBlackToken rest.Middleware

	LoginLimiter     *limit.PeriodLimit
	GetUrlLimter     *limit.PeriodLimit
	LoginFailLimiter *limit.PeriodLimit
	GetUrlFailLimter *limit.PeriodLimit
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.DSN)

	var bf *bloom.Filter
	var rds *redis.Redis

	if len(c.CacheRedis) > 0 {
		rds = redis.MustNewRedis(c.CacheRedis[0].RedisConf)
		bf = bloom.New(rds, shortURLBloomKey, shortURLBloomBits)
	}

	return &ServiceContext{
		Config:          c,
		Validate:        validator.New(),
		SequenceModel:   model.NewSequenceModel(conn, c.CacheRedis),
		UrlmapModel:     model.NewUrlmapModel(conn, c.CacheRedis),
		UsersModel:      model.NewUsersModel(conn, c.CacheRedis),
		Bloom:           bf,
		Redis:           rds,
		CheckBlackToken: middleware.NewCheckBlackTokenMiddleware(c.Auth.AccessSecret, rds).Handle,

		LoginLimiter:     limit.NewPeriodLimit(5, 60, rds, "login:pair:"),
		LoginFailLimiter: limit.NewPeriodLimit(10, 60, rds, "loginfail:username:"),
		GetUrlLimter:     limit.NewPeriodLimit(20, 60, rds, "surlrate:url"),
		GetUrlFailLimter: limit.NewPeriodLimit(10, 60, rds, "surlrate:url"),
	}
}
