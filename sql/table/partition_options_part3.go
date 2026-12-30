package table

import (
	ksql "github.com/kovey/db-go/v3"
	"strconv"
	"strings"
)

func (p *PartitionOptions) List() ksql.PartitionOptionsRangeInterface {
	p.list = &PartitionOptionsRange{}
	return p.list
}

func (p *PartitionOptions) Sub() ksql.PartitionOptionsSubInterface {
	p.sub = &PartitionOptionsSub{}
	return p.sub
}

func (p *PartitionOptions) Definition(name string) ksql.PartitionDefinitionInterface {
	define := &PartitionDefinition{name: name}
	p.defines = append(p.defines, define)
	return define
}

func (p *PartitionOptions) Build(builder *strings.Builder) {
	builder.WriteString(" PARTITION BY")
	if p.hash != nil {
		p.hash.Build(builder)
	}

	if p.key != nil {
		p.key.Build(builder)
	}

	if p.rge != nil {
		p.rge.Build(builder)
	}

	if p.list != nil {
		p.list.Build(builder)
	}

	if p.num > 0 {
		builder.WriteString(" PARTITIONS ")
		builder.WriteString(strconv.Itoa(int(p.num)))
	}

	if p.sub != nil {
		p.sub.Build(builder)
	}

	for _, define := range p.defines {
		builder.WriteString(" ")
		define.Build(builder)
	}
}
