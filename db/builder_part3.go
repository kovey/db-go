package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	ksql "github.com/kovey/db-go/v3"
	"strings"
)

func (b *Builder[T]) OrderDesc(column string) ksql.BuilderInterface[T] {
	b.query.OrderDesc(column)
	return b
}

func (b *Builder[T]) Group(column ...string) ksql.BuilderInterface[T] {
	b.query.Group(column...)
	return b
}

func (b *Builder[T]) Join(table string) ksql.JoinInterface {
	return b.query.Join(table)
}

func (b *Builder[T]) JoinExpress(express ksql.ExpressInterface) ksql.JoinInterface {
	return b.query.JoinExpress(express)
}

func (b *Builder[T]) LeftJoin(table string) ksql.JoinInterface {
	return b.query.LeftJoin(table)
}

func (b *Builder[T]) RightJoin(table string) ksql.JoinInterface {
	return b.query.RightJoin(table)
}

func (b *Builder[T]) ForUpdate() ksql.BuilderInterface[T] {
	b.query.For().Update()
	return b
}

func (b *Builder[T]) For() ksql.ForInterface {
	return b.query.For()
}

func (b *Builder[T]) All(ctx context.Context) error {
	if b.models == nil {
		return errors.New("models slice is nil")
	}
	if b._conn() == nil {
		return Err_Database_Not_Initialized
	}
	return QueryBy(ctx, b._conn(), b.query, b.models)
}

func (b *Builder[T]) First(ctx context.Context) error {
	if any(b.model) == nil {
		return errors.New("model is nil")
	}
	if b.conn == nil {
		return QueryRow(ctx, b.query, b.model)
	}

	return b.conn.QueryRow(ctx, b.query, b.model)
}

func (b *Builder[T]) _conn() ksql.ConnectionInterface {
	if b.conn != nil {
		return b.conn
	}

	conn, _ := defaultConn()
	return conn
}

func _scanNum[T uint64 | float64](ctx context.Context, conn ksql.ConnectionInterface, query ksql.SqlInterface) (T, error) {
	if conn == nil {
		return 0, Err_Database_Not_Initialized
	}
	cc := NewContext(ctx)
	cc.SqlLogStart(query)
	defer cc.SqlLogEnd()

	stmt, err := conn.Prepare(cc, query)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	row := stmt.QueryRowContext(cc, query.Binds()...)
	if err := row.Err(); err != nil {
		return 0, _err(err, query)
	}

	var num *T
	if err := row.Scan(&num); err != nil {
		return 0, _err(err, query)
	}

	if num == nil {
		return 0, nil
	}

	return *num, nil
}

func (b *Builder[T]) SumFloat(ctx context.Context, column string) (float64, error) {
	q := b.query.Clone()
	q.ClearColumns()
	q.Func("SUM", column, column)
	return _scanNum[float64](ctx, b._conn(), q)
}

func (b *Builder[T]) SumInt(ctx context.Context, column string) (uint64, error) {
	q := b.query.Clone()
	q.ClearColumns()
	q.Func("SUM", column, column)
	return _scanNum[uint64](ctx, b._conn(), q)
}

func (b *Builder[T]) Count(ctx context.Context) (uint64, error) {
	q := b.query.Clone()
	q.ClearOrder().ClearLimit().ClearFor()
	if q.HasGroup() || q.IsDistinct() {
		outer := NewQuery().TableBy(q, "__kcount").ColumnsExpress(Raw("COUNT(1) as count"))
		return _scanNum[uint64](ctx, b._conn(), outer)
	}
	q.ClearColumns().ClearGroup().ClearHaving()
	q.ColumnsExpress(Raw("COUNT(1) as count"))
	return _scanNum[uint64](ctx, b._conn(), q)
}

func (b *Builder[T]) Exist(ctx context.Context) (bool, error) {
	conn := b._conn()
	if conn == nil {
		return false, Err_Database_Not_Initialized
	}
	q := b.query.Clone()
	q.ClearLimit().ClearOrder().Limit(1)
	cc := NewContext(ctx)
	cc.SqlLogStart(q)
	defer cc.SqlLogEnd()

	stmt, err := conn.Prepare(cc, q)
	if err != nil {
		return false, err
	}
	defer stmt.Close()

	rows, err := stmt.QueryContext(cc, q.Binds()...)
	if err != nil {
		return false, _err(err, q)
	}

	defer rows.Close()
	if rows.Next() {
		return true, nil
	}
	if err := rows.Err(); err != nil {
		return false, _err(err, q)
	}
	return false, nil
}

func offset(page, pageSize int64) int {
	return int((page - 1) * pageSize)
}

func (b *Builder[T]) Pagination(ctx context.Context, page, pageSize int64) (ksql.PaginationInterface[T], error) {
	if page < 1 || pageSize < 1 {
		return nil, Err_Invalid_Pagination
	}
	if b.models == nil {
		return nil, errors.New("models slice is nil")
	}
	ctx = NewContext(ctx)
	total := &Builder[T]{query: b.query.Clone(), conn: b.conn}
	count, err := total.Count(ctx)
	if err != nil {
		return nil, err
	}
	b.query.Limit(int(pageSize)).Offset(offset(page, pageSize))
	if err := b.All(ctx); err != nil {
		return nil, err
	}
	pageInfo := NewPageInfo(*b.models)
	pageInfo.Set(count, uint64(pageSize))
	return pageInfo, nil
}

func (b *Builder[T]) WithConn(conn ksql.ConnectionInterface) ksql.BuilderInterface[T] {
	if b.conn != nil {
		return b
	}

	b.conn = conn
	return b
}

func (b *Builder[T]) OnRow(hook func(ksql.RowInterface)) ksql.BuilderInterface[T] {
	if setter, ok := b.query.(interface {
		OnRow(func(ksql.RowInterface)) ksql.QueryInterface
	}); ok {
		setter.OnRow(hook)
	}
	return b
}

func (b *Builder[T]) Max(ctx context.Context, column string) error {
	return b._aggregate(ctx, "MAX", column)
}

func (b *Builder[T]) Min(ctx context.Context, column string) error {
	return b._aggregate(ctx, "MIN", column)
}

func (b *Builder[T]) _aggregate(ctx context.Context, fun, column string) error {
	if any(b.model) == nil {
		return errors.New("model is nil")
	}
	dest := b._aggregateDest(column)
	if dest == nil {
		return fmt.Errorf("aggregate column %s not found in model columns", column)
	}
	q := b.query.Clone()
	q.ClearColumns().ClearOrder().ClearLimit().ClearFor()
	q.Func(fun, column, column)
	return _scanInto(ctx, b._conn(), q, dest)
}

func (b *Builder[T]) _aggregateDest(column string) any {
	colModel, ok := any(b.model).(interface {
		Columns() []string
		Values() []any
	})
	if !ok {
		return nil
	}
	cols := colModel.Columns()
	vals := colModel.Values()
	name := column
	if idx := strings.LastIndex(name, "."); idx >= 0 {
		name = name[idx+1:]
	}
	for i, col := range cols {
		if col == column || col == name {
			if i < len(vals) {
				return vals[i]
			}
		}
	}
	if len(vals) == 1 {
		return vals[0]
	}
	return nil
}

func _scanInto(ctx context.Context, conn ksql.ConnectionInterface, query ksql.SqlInterface, dest any) error {
	if conn == nil {
		return Err_Database_Not_Initialized
	}
	cc := NewContext(ctx)
	cc.SqlLogStart(query)
	defer cc.SqlLogEnd()
	stmt, err := conn.Prepare(cc, query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	row := stmt.QueryRowContext(cc, query.Binds()...)
	if err := row.Err(); err != nil {
		return _err(err, query)
	}
	if err := row.Scan(dest); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return _err(err, query)
	}
	return nil
}

func Build[T ksql.RowInterface](row T) ksql.BuilderInterface[T] {
	return NewBuilder(row)
}
