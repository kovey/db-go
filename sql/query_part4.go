package sql

import (
	ksql "github.com/kovey/db-go/v3"
)

func (o *Query) Join(table string) ksql.JoinInterface {
	return o._join(table).Inner()
}

func (o *Query) _joinExpress(express ksql.ExpressInterface) ksql.JoinInterface {
	join := NewJoin()
	join.Express(express)
	o.join = append(o.join, join)
	return join
}

func (o *Query) JoinExpress(express ksql.ExpressInterface) ksql.JoinInterface {
	return o._joinExpress(express)
}

func (o *Query) LeftJoin(table string) ksql.JoinInterface {
	return o._join(table).Left()
}

func (o *Query) RightJoin(table string) ksql.JoinInterface {
	return o._join(table).Right()
}

func (o *Query) HavingBetween(column string, begin, end any) ksql.QueryInterface {
	o.having.Between(column, begin, end)
	return o
}

func (o *Query) HavingNotBetween(column string, begin, end any) ksql.QueryInterface {
	o.having.NotBetween(column, begin, end)
	return o
}

func (o *Query) HavingIsNull(column string) ksql.QueryInterface {
	o.having.IsNull(column)
	return o
}

func (o *Query) HavingIsNotNull(column string) ksql.QueryInterface {
	o.having.IsNotNull(column)
	return o
}

func (o *Query) HavingIn(column string, val []any) ksql.QueryInterface {
	o.having.In(column, val)
	return o
}

func (o *Query) HavingNotIn(column string, val []any) ksql.QueryInterface {
	o.having.NotIn(column, val)
	return o
}

func (o *Query) HavingInBy(column string, sub ksql.QueryInterface) ksql.QueryInterface {
	o.having.InBy(column, sub)
	return o
}

func (o *Query) HavingNotInBy(column string, sub ksql.QueryInterface) ksql.QueryInterface {
	o.having.NotInBy(column, sub)
	return o
}

func (o *Query) Having(column string, op ksql.Op, val any) ksql.QueryInterface {
	o.having.Having(column, op, val)
	return o
}

func (o *Query) HavingExpress(expresses ...ksql.ExpressInterface) ksql.QueryInterface {
	for _, raw := range expresses {
		o.having.Express(raw)
	}
	return o
}

func (q *Query) AndHaving(call func(h ksql.HavingInterface)) ksql.QueryInterface {
	if call == nil {
		return q
	}
	q.having.AndHaving(call)
	return q
}

func (o *Query) OrHaving(call func(h ksql.HavingInterface)) ksql.QueryInterface {
	if call == nil {
		return o
	}
	o.having.OrHaving(call)
	return o
}

func (o *Query) ForUpdate() ksql.QueryInterface {
	o.forSql.Update()
	return o
}

func (o *Query) Distinct() ksql.QueryInterface {
	o.modifer = "DISTINCT"
	return o
}

func (o *Query) FuncDistinct(fun, column, as string) ksql.QueryInterface {
	o.columns.Append(&columnInfo{prefix: "DISTINCT", column: column, fun: fun, as: as})
	return o
}

func (o *Query) All() ksql.QueryInterface {
	o.modifer = "ALL"
	return o
}
