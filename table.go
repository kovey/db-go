package ksql

import (
	"strings"
)

type TableIndexInterface interface {
	Type(typ IndexType) TableIndexInterface
	SubType(subType IndexSubType) TableIndexInterface
	Algorithm(algorithm IndexAlg) TableIndexInterface
	Column(name string, length int, order Order) TableIndexInterface
	Express(express string, order Order) TableIndexInterface
	Columns(columns ...string) TableIndexInterface
	BlockSize(size string) TableIndexInterface
	WithParser(parserName string) TableIndexInterface
	Comment(comment string) TableIndexInterface
	Visible() TableIndexInterface
	Invisible() TableIndexInterface
	EngineAttribute(attr string) TableIndexInterface
	SecondaryEngineAttribute(attr string) TableIndexInterface
	Constraint(symbol string) TableIndexInterface
	Primary() TableIndexInterface
	Unique() TableIndexInterface
	Foreign() TableIndexInterface
	Reference(table string) ColumnReferenceInterface
	Build(builder *strings.Builder)
}

type TableOptionsInterface interface {
	Append(key TableOptKey, value string) TableOptionsInterface
	AppendWithPrefix(prefix TableOptPrefix, key TableOptKey, value string) TableOptionsInterface
	AppendWith(key TableOptKey, value TableOptVal) TableOptionsInterface
	InsertMethod(value InsertMethod) TableOptionsInterface
	StartTransation() TableOptionsInterface
	RowFormat(value RowFormat) TableOptionsInterface
	Build(builder *strings.Builder)
	Union(tables ...string) TableOptionsInterface
	SpaceOption(name string, storage ColumnStorage) TableOptionsInterface
}

type PartitionOptionsKeyInterface interface {
	Algorithm(alg string) PartitionOptionsKeyInterface
	Linear() PartitionOptionsKeyInterface
	Build(builder *strings.Builder)
}

type PartitionOptionsRangeInterface interface {
	Expr(expr string) PartitionOptionsRangeInterface
	Columns(columns []string) PartitionOptionsRangeInterface
	Build(builder *strings.Builder)
}

type PartitionOptionsSubInterface interface {
	Hash(expr string) PartitionOptionsSubInterface
	Key(columns []string) PartitionOptionsKeyInterface
	Build(builder *strings.Builder)
}

type PartitionDefinitionLessthanInterface interface {
	Expr(expr string) PartitionDefinitionLessthanInterface
	ValueList(valueList []string) PartitionDefinitionLessthanInterface
	Build(builder *strings.Builder)
	MaxValue() PartitionDefinitionLessthanInterface
}

type PartitionDefinitionInInterface interface {
	Build(builder *strings.Builder)
}

type PartitionDefinitionValuesInterface interface {
	LessThan() PartitionDefinitionLessthanInterface
	In(valueList []string) PartitionDefinitionInInterface
	Build(builder *strings.Builder)
}

type PartitionDefinitionSubInterface interface {
	Build(builder *strings.Builder)
	Option(key PartitionDefinitionOptKey, value string) PartitionDefinitionSubInterface
}

type PartitionDefinitionInterface interface {
	Values() PartitionDefinitionValuesInterface
	Option(key PartitionDefinitionOptKey, value string) PartitionDefinitionInterface
	Sub(name string) PartitionDefinitionSubInterface
	Build(builder *strings.Builder)
}

type PartitionOptionsHashInterface interface {
	Linear() PartitionOptionsHashInterface
	Build(builder *strings.Builder)
}

type PartitionOptionsInterface interface {
	Hash(expr string) PartitionOptionsHashInterface
	Key(columns []string) PartitionOptionsKeyInterface
	Range() PartitionOptionsRangeInterface
	List() PartitionOptionsRangeInterface
	Sub() PartitionOptionsSubInterface
	Definition(name string) PartitionDefinitionInterface
	Build(builder *strings.Builder)
}

type AlterOptAlg string

const (
	Alter_Opt_Alg_Default AlterOptAlg = "DEFAULT"
)

const (
	Alter_Opt_Alg_Instant AlterOptAlg = "INSTANT"
)

const (
	Alter_Opt_Alg_Inplace AlterOptAlg = "INPLACE"
)

const (
	Alter_Opt_Alg_Copy AlterOptAlg = "COPY"
)

type BuildInterface interface {
	Build(builder *strings.Builder)
}

type AlterColumnInterface interface {
	BuildInterface
	Column(column string) AlterColumnInterface
	Default(value string) AlterColumnInterface
	DefaultExpress(expr string) AlterColumnInterface
	Visible() AlterColumnInterface
	Invisible() AlterColumnInterface
	DropDefault() AlterColumnInterface
}

type AlterIndexInterface interface {
	BuildInterface
	Index(index string) AlterIndexInterface
	Visible() AlterIndexInterface
	Invisible() AlterIndexInterface
}
