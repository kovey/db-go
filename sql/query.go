package sql

import (
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/sql/operator"
	"strings"
)

type columnInfo struct {
	fun    string
	column string
	as     string
	prefix string
	isFunc bool
	expr   ksql.ExpressInterface
}

func (c *columnInfo) Binds() []any {
	if c.expr == nil {
		return nil
	}

	return c.expr.Binds()
}

type columnInfos struct {
	columns []*columnInfo
	binds   []any
}

func (c *columnInfos) Empty() bool {
	return len(c.columns) == 0
}

func (c *columnInfos) Build(builder *strings.Builder) {
	for index, column := range c.columns {
		if index > 0 {
			builder.WriteString(", ")
		}
		column.Build(builder)
		c.binds = append(c.binds, column.Binds()...)
	}
}

func (c *columnInfos) Append(column *columnInfo) {
	c.columns = append(c.columns, column)
}

func (c *columnInfo) Build(builder *strings.Builder) {
	if c.expr != nil {
		builder.WriteString(c.expr.Statement())
	} else if c.isFunc {
		builder.WriteString(c.fun)
		builder.WriteString("(")
		if c.prefix != "" {
			builder.WriteString(c.prefix)
			operator.BuildColumnString(c.column, builder)
		} else {
			operator.Column(c.column, builder)
		}
		builder.WriteString(")")
	} else {
		builder.WriteString(c.prefix)
		if c.prefix != "" {
			operator.BuildColumnString(c.column, builder)
		} else {
			operator.Column(c.column, builder)
		}
	}

	if c.as != "" {
		builder.WriteString(" AS")
		operator.BuildColumnString(c.as, builder)
	}
}

type orderMeta struct {
	column *columnInfo
	typ    string
}

func (o *orderMeta) Build(builder *strings.Builder) {
	o.column.Build(builder)
	builder.WriteString(" ")
	builder.WriteString(o.typ)
}

type orderInfo struct {
	columns []*orderMeta
	with    string
}

func (o *orderInfo) Append(column *orderMeta) {
	o.columns = append(o.columns, column)
}

func (o *orderInfo) Empty() bool {
	return len(o.columns) == 0
}

func (o *orderInfo) Build(builder *strings.Builder) {
	builder.WriteString(" ORDER BY ")
	for index, column := range o.columns {
		if index > 0 {
			builder.WriteString(", ")
		}
		column.Build(builder)
	}

	if o.with != "" {
		builder.WriteString(", ")
		builder.WriteString(o.with)
	}
}

type groupInfo struct {
	columns *columnInfos
	with    string
}

func newGroupInfo() *groupInfo {
	return &groupInfo{columns: &columnInfos{}}
}

func (o *groupInfo) Empty() bool {
	return o.columns.Empty()
}

func (o *groupInfo) Build(builder *strings.Builder) {
	builder.WriteString("GROUP BY ")
	o.columns.Build(builder)
	if o.with != "" {
		builder.WriteString(", ")
		builder.WriteString(o.with)
	}
}

type tableInfo struct {
	table string
	sub   ksql.QueryInterface
	as    string
}

func (t *tableInfo) Build(builder *strings.Builder) {
	if t.sub != nil {
		builder.WriteString(" (")
		builder.WriteString(t.sub.Prepare())
		builder.WriteString(")")
	} else {
		operator.BuildColumnString(t.table, builder)
	}

	if t.as != "" {
		builder.WriteString(" AS")
		operator.BuildColumnString(t.as, builder)
	}
}

func (t *tableInfo) Binds() []any {
	if t.sub == nil {
		return nil
	}

	return t.sub.Binds()
}

type window struct {
	name string
	as   string
}

func (w *window) Build(builder *strings.Builder) {
	operator.BuildColumnString(w.name, builder)
	builder.WriteString(" AS")
	operator.BuildColumnString(w.as, builder)
}

type windows struct {
	data []*window
}

func (w *windows) Empty() bool {
	return len(w.data) == 0
}

func (w *windows) Append(wd *window) {
	w.data = append(w.data, wd)
}

func (w *windows) Build(builder *strings.Builder) {
	builder.WriteString("WINDOW")
	for index, window := range w.data {
		if index > 0 {
			builder.WriteString(",")
		}
		window.Build(builder)
	}
}

type limitInfo struct {
	hasLimit  bool
	limit     int
	hasOffset bool
	offset    int
}

func (l *limitInfo) Binds() []any {
	var res []any
	if l.hasLimit {
		res = append(res, l.limit)
	}
	if l.hasOffset {
		res = append(res, l.offset)
	}

	return res
}

func (l *limitInfo) Build(builder *strings.Builder) {
	if l.hasLimit {
		builder.WriteString(" LIMIT ?")
	}

	if l.hasOffset {
		builder.WriteString(" OFFSET ?")
	}
}

type Query struct {
	*base
	modifer          string
	table            *tableInfo
	columns          *columnInfos
	intoVars         []string
	where            ksql.WhereInterface
	join             []ksql.JoinInterface
	limitInfo        *limitInfo
	order            *orderInfo
	group            *groupInfo
	having           ksql.HavingInterface
	sharding         ksql.Sharding
	initBinds        []any
	forSql           *For
	partitions       []string
	highPriority     string
	straightJoin     string
	sqlSmallResult   string
	sqlBigResult     string
	sqlBufferResult  string
	sqlNoCache       string
	sqlCalcFoundRows string
	windows          *windows
	rowHooks         []func(ksql.RowInterface)
}
