package sql

import (
	ksql "github.com/kovey/db-go/v3"
)

func (o *Query) DistinctRow() ksql.QueryInterface {
	o.modifer = "DISTINCTROW"
	return o
}

func (o *Query) HighPriority() ksql.QueryInterface {
	o.highPriority = "HIGH_PRIORITY"
	return o
}

func (o *Query) StraightJoin() ksql.QueryInterface {
	o.straightJoin = "STRAIGHT_JOIN"
	return o
}

func (o *Query) SqlSmallResult() ksql.QueryInterface {
	o.sqlSmallResult = "SQL_SMALL_RESULT"
	return o
}

func (o *Query) SqlBigResult() ksql.QueryInterface {
	o.sqlBigResult = "SQL_BIG_RESULT"
	return o
}

func (o *Query) SqlBufferResult() ksql.QueryInterface {
	o.sqlBufferResult = "SQL_BUFFER_RESULT"
	return o
}

func (o *Query) SqlNoCache() ksql.QueryInterface {
	o.sqlNoCache = "SQL_NO_CACHE"
	return o
}

func (o *Query) SqlCalcFoundRows() ksql.QueryInterface {
	o.sqlCalcFoundRows = "SQL_CALC_FOUND_ROWS"
	return o
}

func (o *Query) Partitions(names ...string) ksql.QueryInterface {
	o.partitions = append(o.partitions, names...)
	return o
}

func (o *Query) GroupWithRollUp() ksql.QueryInterface {
	o.group.with = "WITH ROLLUP"
	return o
}

func (o *Query) Window(win, as string) ksql.QueryInterface {
	o.windows.Append(&window{name: win, as: as})
	return o
}

func (o *Query) OrderWithRollUp() ksql.QueryInterface {
	o.order.with = "WITH ROLLUP"
	return o
}

func (o *Query) For() ksql.ForInterface {
	return o.forSql
}

func (o *Query) WhereInCall(column string, call func(query ksql.QueryInterface)) ksql.QueryInterface {
	query := NewQuery()
	call(query)
	o.where.InBy(column, query)
	return o
}

func (o *Query) WhereNotInCall(column string, call func(query ksql.QueryInterface)) ksql.QueryInterface {
	query := NewQuery()
	call(query)
	o.where.NotInBy(column, query)
	return o
}
