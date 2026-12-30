package sql

import (
	ksql "github.com/kovey/db-go/v3"
)

func (o *Query) Columns(columns ...string) ksql.QueryInterface {
	for _, column := range columns {
		o.columns.Append(&columnInfo{column: column})
	}

	return o
}

func (o *Query) ColumnsExpress(columns ...ksql.ExpressInterface) ksql.QueryInterface {
	for _, column := range columns {
		o.columns.Append(&columnInfo{expr: column})
	}

	return o
}

func (o *Query) _data(data ...any) {
	o.binds = append(o.binds, data...)
}

func (o *Query) WhereIsNull(column string) ksql.QueryInterface {
	o.where.IsNull(column)
	return o
}

func (o *Query) WhereIsNotNull(column string) ksql.QueryInterface {
	o.where.IsNotNull(column)
	return o
}

func (o *Query) WhereIn(column string, val []any) ksql.QueryInterface {
	o.where.In(column, val)
	return o
}

func (o *Query) WhereNotIn(column string, val []any) ksql.QueryInterface {
	o.where.NotIn(column, val)
	return o
}

func (o *Query) WhereInBy(column string, sub ksql.QueryInterface) ksql.QueryInterface {
	o.where.InBy(column, sub)
	return o
}

func (o *Query) WhereNotInBy(column string, sub ksql.QueryInterface) ksql.QueryInterface {
	o.where.NotInBy(column, sub)
	return o
}

func (o *Query) Where(column string, op ksql.Op, val any) ksql.QueryInterface {
	o.where.Where(column, op, val)
	return o
}

func (o *Query) WhereExpress(expresses ...ksql.ExpressInterface) ksql.QueryInterface {
	for _, express := range expresses {
		o.where.Express(express)
	}

	return o
}

func (o *Query) OrWhere(call func(w ksql.WhereInterface)) ksql.QueryInterface {
	if call == nil {
		return o
	}
	o.where.OrWhere(call)
	return o
}

func (q *Query) AndWhere(call func(w ksql.WhereInterface)) ksql.QueryInterface {
	if call == nil {
		return q
	}

	q.where.AndWhere(call)
	return q
}

func (o *Query) Between(column string, begin, end any) ksql.QueryInterface {
	o.where.Between(column, begin, end)
	return o
}

func (o *Query) NotBetween(column string, begin, end any) ksql.QueryInterface {
	o.where.NotBetween(column, begin, end)
	return o
}

func (o *Query) Limit(limit int) ksql.QueryInterface {
	o.limitInfo.hasLimit = true
	o.limitInfo.limit = limit
	return o
}

func (o *Query) Offset(offset int) ksql.QueryInterface {
	o.limitInfo.hasOffset = true
	o.limitInfo.offset = offset
	return o
}

func (o *Query) Pagination(page, pageSize int) ksql.QueryInterface {
	o.Limit(pageSize)
	o.Offset((page - 1) * pageSize)
	return o
}

func (o *Query) Order(columns ...string) ksql.QueryInterface {
	for _, column := range columns {
		o.order.Append(&orderMeta{column: &columnInfo{column: column}, typ: "ASC"})
	}
	return o
}

func (o *Query) OrderDesc(columns ...string) ksql.QueryInterface {
	for _, column := range columns {
		o.order.Append(&orderMeta{column: &columnInfo{column: column}, typ: "DESC"})
	}
	return o
}

func (o *Query) Group(columns ...string) ksql.QueryInterface {
	for _, column := range columns {
		o.group.columns.Append(&columnInfo{column: column})
	}
	return o
}

func (o *Query) _join(table string) ksql.JoinInterface {
	join := NewJoin()
	join.Table(table)
	o.join = append(o.join, join)
	return join
}
