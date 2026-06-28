package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PostModel = (*customPostModel)(nil)

type (
	// PostModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPostModel.
	PostModel interface {
		postModel
		FindByPage(ctx context.Context, offset, limit int) ([]*Post, int64, error)
		withSession(session sqlx.Session) PostModel
	}

	customPostModel struct {
		*defaultPostModel
	}
)

func NewPostModel(conn sqlx.SqlConn) PostModel {
	return &customPostModel{
		defaultPostModel: newPostModel(conn),
	}
}

func (m *customPostModel) withSession(session sqlx.Session) PostModel {
	return NewPostModel(sqlx.NewSqlConnFromSession(session))
}

func (m *customPostModel) FindByPage(ctx context.Context, offset, limit int) ([]*Post, int64, error) {
	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE deleted_at IS NULL", m.table)
	if err := m.conn.QueryRowCtx(ctx, &total, countQuery); err != nil {
		return nil, 0, err
	}

	var posts []*Post
	dataQuery := fmt.Sprintf("SELECT %s FROM %s WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT ? OFFSET ?",
		postRows, m.table)
	if err := m.conn.QueryRowsCtx(ctx, &posts, dataQuery, limit, offset); err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}
