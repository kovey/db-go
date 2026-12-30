package sql

import (
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/sql/operator"
	"strings"
)

func NewQuery() *Query {
	q := &Query{
		base: newBase(), where: NewWhere(), having: NewHaving(), sharding: ksql.Sharding_None, columns: &columnInfos{}, group: newGroupInfo(), order: &orderInfo{},
		forSql: &For{}, table: &tableInfo{}, windows: &windows{}, limitInfo: &limitInfo{},
	}
	q.opChain.Append(q._keyword, q._columns, q._into, q._from, q._partition, q._joinInfo, q._where, q._group, q._having, q._window, q._order, q._limit, q._for)
	return q
}

func (o *Query) _keyword(builder *strings.Builder) {
	builder.WriteString("SELECT")
	operator.BuildPureString(o.modifer, builder)
	operator.BuildPureString(o.highPriority, builder)
	operator.BuildPureString(o.straightJoin, builder)
	operator.BuildPureString(o.sqlSmallResult, builder)
	operator.BuildPureString(o.sqlBigResult, builder)
	operator.BuildPureString(o.sqlBufferResult, builder)
	operator.BuildPureString(o.sqlNoCache, builder)
	operator.BuildPureString(o.sqlCalcFoundRows, builder)
}

func (o *Query) _columns(builder *strings.Builder) {
	if o.columns.Empty() {
		builder.WriteString(" *")
		return
	}

	builder.WriteString(" ")
	o.columns.Build(builder)
	o.binds = append(o.binds, o.columns.binds...)
}

func (o *Query) _into(builder *strings.Builder) {
	if len(o.intoVars) == 0 {
		return
	}

	builder.WriteString(" INTO ")
	for index, intoVar := range o.intoVars {
		if index > 0 {
			builder.WriteString(",")
		}

		operator.BuildColumnString(intoVar, builder)
	}
}

func (o *Query) _from(builder *strings.Builder) {
	builder.WriteString(" FROM")
	o.table.Build(builder)
	o.binds = append(o.binds, o.table.Binds()...)
}

func (o *Query) _joinInfo(builder *strings.Builder) {
	if len(o.join) == 0 {
		return
	}

	for _, join := range o.join {
		builder.WriteString(" ")
		join.Build(builder)
		o.binds = append(o.binds, join.Binds()...)
	}
}

func (o *Query) _partition(builder *strings.Builder) {
	if len(o.partitions) == 0 {
		return
	}

	builder.WriteString(" PARTITION (")
	for index, partition := range o.partitions {
		if index > 0 {
			builder.WriteString(", ")
		}

		operator.Column(partition, builder)
	}
	builder.WriteString(")")
}

func (o *Query) _where(builder *strings.Builder) {
	if o.where.Empty() {
		return
	}

	builder.WriteString(" ")
	o.where.Build(builder)
	o.binds = append(o.binds, o.where.Binds()...)
}

func (o *Query) _group(builder *strings.Builder) {
	if o.group.Empty() {
		return
	}

	builder.WriteString(" ")
	o.group.Build(builder)
}

func (o *Query) _having(builder *strings.Builder) {
	if o.having.Empty() {
		return
	}

	builder.WriteString(" ")
	o.having.Build(builder)
	o.binds = append(o.binds, o.having.Binds()...)
}

func (o *Query) _window(builder *strings.Builder) {
	if o.windows.Empty() {
		return
	}

	builder.WriteString(" ")
	o.windows.Build(builder)
}

func (o *Query) _order(builder *strings.Builder) {
	if o.order.Empty() {
		return
	}

	o.order.Build(builder)
}

func (o *Query) _limit(builder *strings.Builder) {
	if o.limitInfo.hasLimit || o.limitInfo.hasOffset {
		o.limitInfo.Build(builder)
		o.binds = append(o.binds, o.limitInfo.Binds()...)
	}
}

func (o *Query) _for(builder *strings.Builder) {
	if o.forSql.Empty() {
		return
	}

	o.forSql.Build(builder)
}

func (o *Query) Clone() ksql.QueryInterface {
	table := &tableInfo{table: o.table.table, as: o.table.as}
	if o.table.sub != nil {
		table.sub = o.table.sub.Clone()
	}
	columns := &columnInfos{}
	if o.columns != nil {
		for _, col := range o.columns.columns {
			cp := *col
			columns.Append(&cp)
		}
	}
	group := newGroupInfo()
	if o.group != nil {
		group.with = o.group.with
		if o.group.columns != nil {
			for _, col := range o.group.columns.columns {
				cp := *col
				group.columns.Append(&cp)
			}
		}
	}
	order := &orderInfo{}
	if o.order != nil {
		order.with = o.order.with
		for _, ord := range o.order.columns {
			cpCol := *ord.column
			order.Append(&orderMeta{column: &cpCol, typ: ord.typ})
		}
	}
	limit := &limitInfo{}
	if o.limitInfo != nil {
		*limit = *o.limitInfo
	}
	forSql := &For{}
	if o.forSql != nil {
		*forSql = *o.forSql
		forSql.of = append([]string(nil), o.forSql.of...)
	}
	windows := &windows{}
	if o.windows != nil {
		for _, wd := range o.windows.data {
			cp := *wd
			windows.Append(&cp)
		}
	}
	var where ksql.WhereInterface = NewWhere()
	if o.where != nil {
		where = o.where.Clone()
	}
	var having ksql.HavingInterface = NewHaving()
	if o.having != nil {
		having = o.having.Clone()
	}
	q := &Query{
		base: newBase(), where: where, having: having,
		table: table, group: group, initBinds: append([]any(nil), o.initBinds...), order: order,
		intoVars: append([]string(nil), o.intoVars...), limitInfo: limit, modifer: o.modifer,
		forSql: forSql, partitions: append([]string(nil), o.partitions...), highPriority: o.highPriority,
		straightJoin: o.straightJoin, windows: windows, columns: columns, sharding: o.sharding,
		sqlSmallResult: o.sqlSmallResult, sqlBigResult: o.sqlBigResult, sqlBufferResult: o.sqlBufferResult,
		sqlNoCache: o.sqlNoCache, sqlCalcFoundRows: o.sqlCalcFoundRows,
		rowHooks: append([]func(ksql.RowInterface){}, o.rowHooks...),
	}
	for _, j := range o.join {
		if cj, ok := j.(*Join); ok {
			q.join = append(q.join, cj.clone())
			continue
		}
		q.join = append(q.join, j)
	}
	q.opChain.Append(q._keyword, q._columns, q._into, q._from, q._partition, q._joinInfo, q._where, q._group, q._having, q._window, q._order, q._limit, q._for)
	return q
}

func (o *Query) ClearColumns() ksql.QueryInterface {
	o.columns = &columnInfos{}
	return o
}

func (o *Query) ClearOrder() ksql.QueryInterface {
	o.order = &orderInfo{}
	return o
}

func (o *Query) ClearLimit() ksql.QueryInterface {
	o.limitInfo = &limitInfo{}
	return o
}

func (o *Query) ClearFor() ksql.QueryInterface {
	o.forSql = &For{}
	return o
}

func (o *Query) ClearGroup() ksql.QueryInterface {
	o.group = newGroupInfo()
	return o
}

func (o *Query) ClearHaving() ksql.QueryInterface {
	o.having = NewHaving()
	return o
}

func (o *Query) HasGroup() bool {
	return o.group != nil && !o.group.Empty()
}

func (o *Query) IsDistinct() bool {
	return o.modifer == "DISTINCT" || o.modifer == "DISTINCTROW"
}

func (o *Query) OnRow(hook func(ksql.RowInterface)) ksql.QueryInterface {
	if hook != nil {
		o.rowHooks = append(o.rowHooks, hook)
	}
	return o
}

func (o *Query) NotifyRow(row ksql.RowInterface) {
	for _, hook := range o.rowHooks {
		hook(row)
	}
}

func (o *Query) TableBy(operater ksql.QueryInterface, as string) ksql.QueryInterface {
	o.table.sub = operater
	o.table.as = as
	return o
}

func (o *Query) Sharding(sharding ksql.Sharding) {
	o.sharding = sharding
}

func (o *Query) GetSharding() ksql.Sharding {
	return o.sharding
}

func (o *Query) Table(table string) ksql.QueryInterface {
	o.table.table = table
	return o
}

func (o *Query) As(as string) ksql.QueryInterface {
	o.table.as = as
	return o
}

func (o *Query) Func(fun, column, as string) ksql.QueryInterface {
	o.columns.Append(&columnInfo{isFunc: true, column: column, fun: fun, as: as})
	return o
}

func (o *Query) Column(column, as string) ksql.QueryInterface {
	o.columns.Append(&columnInfo{column: column, as: as})
	return o
}

func (o *Query) IntoVar(vars ...string) ksql.QueryInterface {
	o.intoVars = append(o.intoVars, vars...)
	return o
}
