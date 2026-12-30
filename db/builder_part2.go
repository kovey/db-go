package db

import (
	ksql "github.com/kovey/db-go/v3"
)

func (b *Builder[T]) AndWhere(call func(w ksql.WhereInterface)) ksql.BuilderInterface[T] {
	b.query.AndWhere(call)
	return b
}

func (b *Builder[T]) Between(column string, begin, end any) ksql.BuilderInterface[T] {
	b.query.Between(column, begin, end)
	return b
}

func (b *Builder[T]) NotBetween(column string, begin, end any) ksql.BuilderInterface[T] {
	b.query.NotBetween(column, begin, end)
	return b
}

func (b *Builder[T]) Having(column string, op ksql.Op, val any) ksql.BuilderInterface[T] {
	b.query.Having(column, op, val)
	return b
}

func (b *Builder[T]) HavingExpress(expresses ...ksql.ExpressInterface) ksql.BuilderInterface[T] {
	b.query.HavingExpress(expresses...)
	return b
}

func (b *Builder[T]) OrHaving(call func(ksql.HavingInterface)) ksql.BuilderInterface[T] {
	b.query.OrHaving(call)
	return b
}

func (b *Builder[T]) HavingIsNull(column string) ksql.BuilderInterface[T] {
	b.query.HavingIsNull(column)
	return b
}

func (b *Builder[T]) HavingIsNotNull(column string) ksql.BuilderInterface[T] {
	b.query.HavingIsNotNull(column)
	return b
}

func (b *Builder[T]) HavingIn(column string, data []any) ksql.BuilderInterface[T] {
	b.query.HavingIn(column, data)
	return b
}

func (b *Builder[T]) HavingNotIn(column string, data []any) ksql.BuilderInterface[T] {
	b.query.HavingNotIn(column, data)
	return b
}

func (b *Builder[T]) HavingInBy(column string, sub ksql.QueryInterface) ksql.BuilderInterface[T] {
	b.query.HavingInBy(column, sub)
	return b
}

func (b *Builder[T]) HavingNotInBy(column string, sub ksql.QueryInterface) ksql.BuilderInterface[T] {
	b.query.HavingNotInBy(column, sub)
	return b
}

func (b *Builder[T]) HavingBetween(column string, begin, end any) ksql.BuilderInterface[T] {
	b.query.HavingBetween(column, begin, end)
	return b
}

func (b *Builder[T]) HavingNotBetween(column string, begin, end any) ksql.BuilderInterface[T] {
	b.query.HavingNotBetween(column, begin, end)
	return b
}

func (b *Builder[T]) AndHaving(call func(w ksql.HavingInterface)) ksql.BuilderInterface[T] {
	b.query.AndHaving(call)
	return b
}

func (b *Builder[T]) Distinct() ksql.BuilderInterface[T] {
	b.query.Distinct()
	return b
}

func (b *Builder[T]) FuncDistinct(fun, column, as string) ksql.BuilderInterface[T] {
	b.query.FuncDistinct(fun, column, as)
	return b
}

func (b *Builder[T]) Limit(limit int) ksql.BuilderInterface[T] {
	b.query.Limit(limit)
	return b
}

func (b *Builder[T]) Offset(offset int) ksql.BuilderInterface[T] {
	b.query.Offset(offset)
	return b
}

func (b *Builder[T]) Order(column string) ksql.BuilderInterface[T] {
	b.query.Order(column)
	return b
}
