package table

import (
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/sql/operator"
	"strconv"
	"strings"
)

type PartitionDefinitionIn struct {
	valueList []string
}

func (p *PartitionDefinitionIn) Build(builder *strings.Builder) {
	if len(p.valueList) == 0 {
		return
	}
	builder.WriteString(" IN (")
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
}

type PartitionDefinitionValues struct {
	lessThan *PartitionDefinitionLessthan
	in       *PartitionDefinitionIn
}

func (p *PartitionDefinitionValues) LessThan() ksql.PartitionDefinitionLessthanInterface {
	p.lessThan = &PartitionDefinitionLessthan{}
	return p.lessThan
}

func (p *PartitionDefinitionValues) In(valueList []string) ksql.PartitionDefinitionInInterface {
	p.in = &PartitionDefinitionIn{valueList: valueList}
	return p.in
}

func (p *PartitionDefinitionValues) Build(builder *strings.Builder) {
	builder.WriteString(" VALUES ")
	if p.lessThan != nil {
		p.lessThan.Build(builder)
		return
	}

	if p.in != nil {
		p.in.Build(builder)
	}
}

type PartitionDefinitionOption struct {
	key   ksql.PartitionDefinitionOptKey
	value string
	isStr bool
}

func (p *PartitionDefinitionOption) Build(bulder *strings.Builder) {
	bulder.WriteString(string(p.key))
	bulder.WriteString(" = ")
	if p.isStr {
		operator.Quote(p.value, bulder)
	} else {
		bulder.WriteString(p.value)
	}
}

type PartitionDefinitionSub struct {
	name    string
	options []*PartitionDefinitionOption
}

func (p *PartitionDefinitionSub) Option(key ksql.PartitionDefinitionOptKey, value string) ksql.PartitionDefinitionSubInterface {
	p.options = append(p.options, &PartitionDefinitionOption{key: key, value: value, isStr: key.IsStr()})
	return p
}

func (p *PartitionDefinitionSub) Build(bulder *strings.Builder) {
	bulder.WriteString(" SUBPARTITION ")
	operator.Backtick(p.name, bulder)
	if len(p.options) > 0 {
		bulder.WriteString(" ")
	}
	for index, option := range p.options {
		if index > 0 {
			bulder.WriteString(", ")
		}

		option.Build(bulder)
	}
}

type PartitionDefinition struct {
	name     string
	values   *PartitionDefinitionValues
	options  []*PartitionDefinitionOption
	subs     []*PartitionDefinitionSub
	onlyBody bool
}

func (p *PartitionDefinition) Values() ksql.PartitionDefinitionValuesInterface {
	p.values = &PartitionDefinitionValues{}
	return p.values
}

func (p *PartitionDefinition) Option(key ksql.PartitionDefinitionOptKey, value string) ksql.PartitionDefinitionInterface {
	p.options = append(p.options, &PartitionDefinitionOption{key: key, value: value, isStr: key.IsStr()})
	return p
}

func (p *PartitionDefinition) Sub(name string) ksql.PartitionDefinitionSubInterface {
	sub := &PartitionDefinitionSub{name: name}
	p.subs = append(p.subs, sub)
	return sub
}

func (p *PartitionDefinition) Build(builder *strings.Builder) {
	if !p.onlyBody {
		builder.WriteString(" PARTITION ")
	}
	operator.Backtick(p.name, builder)

	if p.values != nil {
		p.values.Build(builder)
	}

	for _, option := range p.options {
		builder.WriteString(" ")
		option.Build(builder)
	}

	for _, sub := range p.subs {
		builder.WriteString(" ")
		sub.Build(builder)
	}
}

type PartitionOptions struct {
	hash    *PartitionOptionsHash
	key     *PartitionOptionsKey
	rge     *PartitionOptionsRange
	list    *PartitionOptionsRange
	num     uint
	sub     *PartitionOptionsSub
	defines []*PartitionDefinition
}

func (p *PartitionOptions) Hash(expr string) ksql.PartitionOptionsHashInterface {
	p.hash = &PartitionOptionsHash{expr: expr}
	return p.hash
}

func (p *PartitionOptions) Key(columns []string) ksql.PartitionOptionsKeyInterface {
	p.key = &PartitionOptionsKey{columns: columns}
	return p.key
}

func (p *PartitionOptions) Range() ksql.PartitionOptionsRangeInterface {
	p.rge = &PartitionOptionsRange{}
	return p.rge
}
