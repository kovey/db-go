package db

import (
	"context"
	ksql "github.com/kovey/db-go/v3"
)

func (t *TableBuilder) HasColumn(ctx context.Context, column string) (bool, error) {
	if t.conn != nil {
		return HasColumnBy(ctx, t.conn, t.table, column)
	}

	return HasColumn(ctx, t.table, column)
}

func (t *TableBuilder) HasIndex(ctx context.Context, index string) (bool, error) {
	if t.conn == nil {
		return HasIndex(ctx, t.table, index)
	}

	return HasIndexBy(ctx, t.conn, t.table, index)
}

func (t *TableBuilder) From(query ksql.QueryInterface) ksql.TableInterface {
	if t.createMode {
		t.create.As(query)
	}

	return t
}

func (t *TableBuilder) Like(table string) ksql.TableInterface {
	if t.createMode {
		t.create.Like(table)
	}

	return t
}

func (t *TableBuilder) IfNotExists() ksql.TableInterface {
	if t.createMode {
		t.create.IfNotExists()
	}

	return t
}
