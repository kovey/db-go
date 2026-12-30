package db

import (
	"errors"
	ksql "github.com/kovey/db-go/v3"
)

var Err_Invalid_Pagination = errors.New("invalid pagination")

type Builder[T ksql.RowInterface] struct {
	query  ksql.QueryInterface
	conn   ksql.ConnectionInterface
	model  T
	models *[]T
}

func NewBuilder[T ksql.RowInterface](model T) *Builder[T] {
	return &Builder[T]{query: NewQuery(), conn: model.Conn(), model: model}
}

func (b *Builder[T]) Sharding(sharding ksql.Sharding) ksql.BuilderInterface[T] {
	b.query.Sharding(sharding)
	return b
}

func (b *Builder[T]) Table(table string) ksql.BuilderInterface[T] {
	b.query.Table(table)
	return b
}

func (b *Builder[T]) TableBy(op ksql.QueryInterface, as string) ksql.BuilderInterface[T] {
	b.query.TableBy(op, as)
	return b
}

func (b *Builder[T]) As(as string) ksql.BuilderInterface[T] {
	b.query.As(as)
	return b
}

func (b *Builder[T]) Column(column, as string) ksql.BuilderInterface[T] {
	b.query.Column(column, as)
	return b
}

func (b *Builder[T]) Func(fun, column, as string) ksql.BuilderInterface[T] {
	b.query.Func(fun, column, as)
	return b
}

func (b *Builder[T]) Columns(columns ...string) ksql.BuilderInterface[T] {
	b.query.Columns(columns...)
	return b
}

func (b *Builder[T]) ColumnsExpress(expresses ...ksql.ExpressInterface) ksql.BuilderInterface[T] {
	b.query.ColumnsExpress(expresses...)
	return b
}

func (b *Builder[T]) Where(column string, op ksql.Op, val any) ksql.BuilderInterface[T] {
	b.query.Where(column, op, val)
	return b
}

func (b *Builder[T]) WhereExpress(express ...ksql.ExpressInterface) ksql.BuilderInterface[T] {
	b.query.WhereExpress(express...)
	return b
}

func (b *Builder[T]) OrWhere(call func(ksql.WhereInterface)) ksql.BuilderInterface[T] {
	b.query.OrWhere(call)
	return b
}

func (b *Builder[T]) WhereIsNull(column string) ksql.BuilderInterface[T] {
	b.query.WhereIsNull(column)
	return b
}

func (b *Builder[T]) WhereIsNotNull(column string) ksql.BuilderInterface[T] {
	b.query.WhereIsNotNull(column)
	return b
}

func (b *Builder[T]) WhereIn(column string, data []any) ksql.BuilderInterface[T] {
	b.query.WhereIn(column, data)
	return b
}

func (b *Builder[T]) WhereNotIn(column string, data []any) ksql.BuilderInterface[T] {
	b.query.WhereNotIn(column, data)
	return b
}

func (b *Builder[T]) WhereInBy(column string, sub ksql.QueryInterface) ksql.BuilderInterface[T] {
	b.query.WhereInBy(column, sub)
	return b
}

func (b *Builder[T]) WhereNotInBy(column string, sub ksql.QueryInterface) ksql.BuilderInterface[T] {
	b.query.WhereNotInBy(column, sub)
	return b
}
