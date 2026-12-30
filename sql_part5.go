package ksql

import (
	"strings"
)

type ReferenceMatch string

const (
	Reference_Match_Full ReferenceMatch = "FULL"
)

const (
	Reference_Match_Patial ReferenceMatch = "PARTIAL"
)

const (
	Reference_Match_Simple ReferenceMatch = "SIMPLE"
)

type ReferenceOnOpt string

const (
	Reference_On_Opt_DELETE ReferenceOnOpt = "DELETE"
)

const (
	Reference_On_Opt_UPDATE ReferenceOnOpt = "UPDATE"
)

type ReferenceOption string

const (
	Reference_Option_Restrict ReferenceOption = "RESTRICT"
)

const (
	Reference_Option_Cascade ReferenceOption = "CASCADE"
)

const (
	Reference_Option_Set_Null ReferenceOption = "SET NULL"
)

const (
	Reference_Option_No_Action ReferenceOption = "NO ACTION"
)

const (
	Reference_Option_Set_Default ReferenceOption = "SET DEFAULT"
)

type ColumnReferenceInterface interface {
	Column(name string, length int, order Order) ColumnReferenceInterface
	Express(express string, order Order) ColumnReferenceInterface
	Match(match ReferenceMatch) ColumnReferenceInterface
	On(op ReferenceOnOpt, option ReferenceOption) ColumnReferenceInterface
	Build(builder *strings.Builder)
}

type ColumnCheckConstraintInterface interface {
	Constraint(symbol string) ColumnCheckConstraintInterface
	Check(expr string) ColumnCheckConstraintInterface
	Enforced() ColumnCheckConstraintInterface
	NotEnforced() ColumnCheckConstraintInterface
	Build(builder *strings.Builder)
}

type ColumnInterface interface {
	Build(builder *strings.Builder)
	Nullable() ColumnInterface
	NotNullable() ColumnInterface
	Default(value string) ColumnInterface
	DefaultExpress(expr string) ColumnInterface
	DefaultBit(value string) ColumnInterface
	Visible() ColumnInterface
	Invisible() ColumnInterface
	AutoIncrement() ColumnInterface
	Unique() ColumnInterface
	Primary() ColumnInterface
	Index() ColumnInterface
	Comment(comment string) ColumnInterface
	Collate(collate string) ColumnInterface
	Format(format ColumnFormat) ColumnInterface
	EngineAttribute(engineAttr string) ColumnInterface
	SecondaryEngineAttribute(secEngineAttr string) ColumnInterface
	Storage(storage ColumnStorage) ColumnInterface
	Reference(table string) ColumnReferenceInterface
	CheckConstraint() ColumnCheckConstraintInterface
	Unsigned() ColumnInterface
	UseCurrent() ColumnInterface
	UseCurrentOnUpdate() ColumnInterface
}

type AddColumnInterface interface {
	AddColumn(column, t string, length, scale int, sets ...string) ColumnInterface
	AddDecimal(column string, length, scale int) ColumnInterface
	AddDouble(column string, length, scale int) ColumnInterface
	AddFloat(column string, length, scale int) ColumnInterface
	AddBinary(column string, length int) ColumnInterface
	AddGeoMetry(column string) ColumnInterface
	AddPolygon(column string) ColumnInterface
	AddPoint(column string) ColumnInterface
	AddLineString(column string) ColumnInterface
	AddBlob(column string) ColumnInterface
	AddText(column string) ColumnInterface
	AddSet(column string, sets []string) ColumnInterface
	AddEnum(column string, options []string) ColumnInterface
	AddDate(column string) ColumnInterface
	AddDateTime(column string) ColumnInterface
	AddTimestamp(column string) ColumnInterface
	AddSmallInt(column string) ColumnInterface
	AddTinyInt(column string) ColumnInterface
	AddBigInt(column string) ColumnInterface
	AddInt(column string) ColumnInterface
	AddString(column string, length int) ColumnInterface
	AddChar(column string, length int) ColumnInterface
}

type PartitionOperateInterface interface {
	BuildInterface
	Drop() PartitionOperateInterface
	Discard() PartitionOperateInterface
	Import() PartitionOperateInterface
	Truncate() PartitionOperateInterface
	Reorganize() PartitionDefinitionInterface
	Exchange(table, validation string) PartitionOperateInterface
	Analyze() PartitionOperateInterface
	Check() PartitionOperateInterface
	Optimize() PartitionOperateInterface
	Rebuild() PartitionOperateInterface
	Repair() PartitionOperateInterface
	Remove() PartitionOperateInterface
}

type AlterInterface interface {
	SqlInterface
	AddColumnInterface
	AlterColumn(column string) AlterColumnInterface
	DropColumn(column string) AlterInterface
	DropColumnIfExists(column string) AlterInterface
	AddIndex(name string) TableIndexInterface
	AlterIndex(index string) AlterIndexInterface
	AddCheck(expr string) ColumnCheckConstraintInterface
	DropCheck(symbol string) AlterInterface
	DropConstraint(symbol string) AlterInterface
	AlterCheck(symbol string) ColumnCheckConstraintInterface
	Algorithm(alg AlterOptAlg) AlterInterface
	DropIndex(name string) AlterInterface
	DropKey(name string) AlterInterface
	DropPrimary() AlterInterface
	DropForeign(name string) AlterInterface
	Force() AlterInterface
	Lock(lock IndexLockOption) AlterInterface
	OrderBy(columns ...string) AlterInterface
	Table(table string) AlterInterface
	ChangeColumn(oldColumn string) ChangeColumnInterface
	ModifyColumn(column string) ModifyColumnInterface
	Comment(comment string) AlterInterface
	AddPrimary(columns ...string) AlterInterface
	AddUnique(name string, columns ...string) TableIndexInterface
	AddForeign(name string, columns ...string) TableIndexInterface
	Default(charset, collate string) AlterInterface
	Charset(charset string) AlterInterface
	Collate(collate string) AlterInterface
	Engine(engine string) AlterInterface
	Rename(as string) AlterInterface
	RenameTo(to string) AlterInterface
	RenameColumn(oldName, newName string) AlterInterface
	RenameKey(oldName, newName string) AlterInterface
	RenameIndex(oldName, newName string) AlterInterface
	WithValidation() AlterInterface
	WithoutValidation() AlterInterface
	DisableKeys() AlterInterface
	EnableKeys() AlterInterface
	DiscardTablespace() AlterInterface
	ImportTablespace() AlterInterface
	ConvertToCharset(charset string, collate string) AlterInterface
	Options() TableOptionsInterface
	AddPartition(name string) PartitionDefinitionInterface
	CoalescePartition(number int) AlterInterface
	PartitionOperate(partitionNames ...string) PartitionOperateInterface
	AddColumnBy(column, t string, length, scale int, sets ...string) TableAddColumnInterface
}

type DeleteInterface interface {
	SqlInterface
	LowPriority() DeleteInterface
	Quick() DeleteInterface
	Ignore() DeleteInterface
	Table(table string) DeleteInterface
	As(as string) DeleteInterface
	Partitions(names ...string) DeleteInterface
	Where(WhereInterface) DeleteInterface
	OrderByDesc(columns ...string) DeleteInterface
	OrderByAsc(columns ...string) DeleteInterface
	Limit(limit int) DeleteInterface
}
