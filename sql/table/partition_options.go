package table

import (
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/sql/operator"
	"strconv"
	"strings"
)

type PartitionOptionsHash struct {
	expr   string
	linear string
}

func (p *PartitionOptionsHash) Linear() ksql.PartitionOptionsHashInterface {
	p.linear = "LINEAR"
	return p
}

func (p *PartitionOptionsHash) Build(builder *strings.Builder) {
	if p.linear != "" {
		builder.WriteString(" ")
		builder.WriteString(p.linear)
	}

	builder.WriteString(" HASH(")
	builder.WriteString(p.expr)
	builder.WriteString(")")
}

type PartitionOptionsKey struct {
	columns   []string
	algorithm string
	linear    string
}

func (p *PartitionOptionsKey) Algorithm(alg string) ksql.PartitionOptionsKeyInterface {
	p.algorithm = alg
	return p
}

func (p *PartitionOptionsKey) Linear() ksql.PartitionOptionsKeyInterface {
	p.linear = "LINEAR"
	return p
}

func (p *PartitionOptionsKey) Build(builder *strings.Builder) {
	if p.linear != "" {
		builder.WriteString(" ")
		builder.WriteString(p.linear)
	}

	if p.algorithm != "" {
		builder.WriteString(" ALGORITHM = ")
		builder.WriteString(p.algorithm)
	}

	builder.WriteString(" (")
	for index, column := range p.columns {
		if index > 0 {
			builder.WriteString(", ")
		}

		operator.Column(column, builder)
	}

	builder.WriteString(")")
}

type PartitionOptionsRange struct {
	columns []string
	expr    string
}

func (p *PartitionOptionsRange) Expr(expr string) ksql.PartitionOptionsRangeInterface {
	if p.columns != nil {
		return p
	}

	p.expr = expr
	return p
}

func (p *PartitionOptionsRange) Columns(columns []string) ksql.PartitionOptionsRangeInterface {
	if p.expr != "" {
		return p
	}

	p.columns = columns
	return p
}

func (p *PartitionOptionsRange) Build(builder *strings.Builder) {
	builder.WriteString(" RANGE")
	if p.expr != "" {
		builder.WriteString("(")
		builder.WriteString(p.expr)
		builder.WriteString(")")
		return
	}

	builder.WriteString(" COLUMNS(")
	for index, column := range p.columns {
		if index > 0 {
			builder.WriteString(", ")
		}

		operator.Column(column, builder)
	}
	builder.WriteString(")")
}

type PartitionOptionsSub struct {
	hash *PartitionOptionsHash
	key  *PartitionOptionsKey
	num  uint
}

func (p *PartitionOptionsSub) Hash(expr string) ksql.PartitionOptionsSubInterface {
	p.hash = &PartitionOptionsHash{expr: expr}
	return p
}

func (p *PartitionOptionsSub) Key(columns []string) ksql.PartitionOptionsKeyInterface {
	p.key = &PartitionOptionsKey{columns: columns}
	return p.key
}

func (p *PartitionOptionsSub) Build(builder *strings.Builder) {
	if p.hash != nil {
		p.hash.Build(builder)
	}

	if p.key != nil {
		p.key.Build(builder)
	}

	builder.WriteString(" PARTITIONS ")
	builder.WriteString(strconv.Itoa(int(p.num)))
}

type PartitionDefinitionLessthan struct {
	expr      string
	valueList []string
	maxValue  string
}

func (p *PartitionDefinitionLessthan) Expr(expr string) ksql.PartitionDefinitionLessthanInterface {
	if p.valueList != nil || p.maxValue != "" {
		return p
	}

	p.expr = expr
	return p
}

func (p *PartitionDefinitionLessthan) ValueList(valueList []string) ksql.PartitionDefinitionLessthanInterface {
	if p.expr != "" || p.maxValue != "" {
		return p
	}

	p.valueList = valueList
	return p
}

func (p *PartitionDefinitionLessthan) Build(builder *strings.Builder) {
	builder.WriteString(" LESS THAN ")
	if p.expr != "" {
		builder.WriteString("(")
		builder.WriteString(p.expr)
		builder.WriteString(")")
		return
	}

	if len(p.valueList) > 0 {
		builder.WriteString("(")
		for index, value := range p.valueList {
			if index > 0 {
				builder.WriteString(", ")
			}

			if _, err := strconv.ParseInt(value, 10, 64); err == nil {
				builder.WriteString(value)
			} else if _, err := strconv.ParseFloat(value, 64); err == nil {
				builder.WriteString(value)
			} else {
				operator.Quote(value, builder)
			}
		}

		builder.WriteString(")")
		return
	}

	if p.maxValue != "" {
		builder.WriteString(p.maxValue)
	}
}

func (p *PartitionDefinitionLessthan) MaxValue() ksql.PartitionDefinitionLessthanInterface {
	if p.expr != "" || p.valueList != nil {
		return p
	}

	p.maxValue = "MAXVALUE"
	return p
}
