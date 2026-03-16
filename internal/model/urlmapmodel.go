package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UrlmapModel = (*customUrlmapModel)(nil)

type (
	// UrlmapModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUrlmapModel.
	UrlmapModel interface {
		urlmapModel
		FindByUserId(ctx context.Context, userId uint64) ([]*Urlmap, error)
	}

	customUrlmapModel struct {
		*defaultUrlmapModel
	}
)

// NewUrlmapModel returns a model for the database table.
func NewUrlmapModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UrlmapModel {
	return &customUrlmapModel{
		defaultUrlmapModel: newUrlmapModel(conn, c, opts...),
	}
}

func (m *customUrlmapModel) FindByUserId(ctx context.Context, userId uint64) ([]*Urlmap, error) {
	var resp []*Urlmap
	query := fmt.Sprintf("select %s from %s where `user_id` = ? order by `id` desc", urlmapRows, m.table)
	if err := m.QueryRowsNoCacheCtx(ctx, &resp, query, userId); err != nil {
		return nil, err
	}

	return resp, nil
}
