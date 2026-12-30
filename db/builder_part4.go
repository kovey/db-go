package db

import (
	ksql "github.com/kovey/db-go/v3"
)

func Rows[T ksql.RowInterface](rows *[]T) ksql.BuilderInterface[T] {
	builder := &Builder[T]{query: NewQuery(), models: rows}
	return builder
}

func Model[T ksql.ModelInterface](model T) ksql.BuilderInterface[T] {
	return NewBuilder(model).Table(model.Table()).Columns(model.Columns()...)
}

func Models[T ksql.ModelInterface](models *[]T) ksql.BuilderInterface[T] {
	var m T
	tmp := m.Clone().(T)
	builder := &Builder[T]{query: NewQuery(), models: models}
	builder.Table(tmp.Table()).Columns(tmp.Columns()...)
	return builder
}

func ShardingModels[T ksql.ModelInterface](table string, models *[]T) ksql.BuilderInterface[T] {
	var m T
	tmp := m
	if cloned := m.Clone(); cloned != nil {
		tmp = cloned.(T)
	}
	builder := &Builder[T]{query: NewQuery(), models: models}
	builder.Columns(tmp.Columns()...).Table(table)
	return builder
}
