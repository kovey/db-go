package sql

import (
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/sql/operator"
	"github.com/kovey/db-go/v3/sql/table"
	"strings"
)

type Alter struct {
	*base
	options           *table.AlterOptions
	tableOptions      *table.Options
	partitionOperates *table.PartitionOperates
	table             string
	orders            []string
}

func NewAlter() *Alter {
	u := &Alter{base: newBase(), options: &table.AlterOptions{}, tableOptions: table.NewOptions(), partitionOperates: &table.PartitionOperates{}}
	u.opChain.Append(u._keyword, u._tableOptions, u._options, u._partitionOptions)
	return u
}

func (u *Alter) _keyword(builder *strings.Builder) {
	builder.WriteString("ALTER TABLE")
	operator.BuildColumnString(u.table, builder)
}

func (u *Alter) _options(builder *strings.Builder) {
	if u.options.Empty() {
		return
	}

	if u.tableOptions.Empty() {
		builder.WriteString(" ")
	} else {
		builder.WriteString(", ")
	}

	u.options.Build(builder)
}

func (u *Alter) _tableOptions(builder *strings.Builder) {
	if u.tableOptions.Empty() {
		return
	}

	builder.WriteString(" ")
	u.tableOptions.Build(builder)
}

func (u *Alter) _partitionOptions(builder *strings.Builder) {
	if u.partitionOperates.Empty() {
		return
	}

	u.partitionOperates.Build(builder)
}

func (u *Alter) AlterColumn(column string) ksql.AlterColumnInterface {
	ac := table.NewAlterColumn().Column(column)
	u.options.Append(ac)
	return ac
}

func (u *Alter) Table(table string) ksql.AlterInterface {
	u.table = table
	return u
}

func (a *Alter) AddCheck(expr string) ksql.ColumnCheckConstraintInterface {
	cc := table.NewColumnCheckConstraint().Check(expr)
	a.options.Append(table.NewAddAlterOption(cc))
	return cc
}

func (a *Alter) DropCheck(symbol string) ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("DROP", "CHECK", symbol))
	return a
}

func (a *Alter) DropConstraint(symbol string) ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("DROP", "CONSTRAINT", symbol))
	return a
}

func (a *Alter) AlterCheck(symbol string) ksql.ColumnCheckConstraintInterface {
	cc := table.NewColumnCheckConstraint().Constraint(symbol)
	a.options.Append(table.NewEditAlterOption(cc))
	return cc
}

func (a *Alter) Algorithm(alg ksql.AlterOptAlg) ksql.AlterInterface {
	a.options.Append(table.NewEqAlterOption("ALGORITHM", string(alg)))
	return a
}

func (a *Alter) ModifyColumn(column string) ksql.ModifyColumnInterface {
	m := table.NewModifyColumn(column)
	a.options.Append(m)
	return m
}

func (a *Alter) ChangeColumn(oldColumn string) ksql.ChangeColumnInterface {
	c := table.NewChangeColumn().Old(oldColumn)
	a.options.Append(c)
	return c
}

func (a *Alter) AddIndex(name string) ksql.TableIndexInterface {
	add := table.NewAddIndex(name)
	a.options.Append(add)
	return add.Index()
}

func (a *Alter) AlterIndex(index string) ksql.AlterIndexInterface {
	al := table.NewAlterIndex().Index(index)
	a.options.Append(al)
	return al
}

func (a *Alter) DropIndex(name string) ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("DROP", "INDEX", name).IsField())
	return a
}

func (a *Alter) DropKey(name string) ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("DROP", "KEY", name).IsField())
	return a
}

func (a *Alter) DropPrimary() ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("DROP", "PRIMARY", "KEY"))
	return a
}

func (a *Alter) DropForeign(name string) ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("DROP", "FOREIGN KEY", name).IsField())
	return a
}

func (a *Alter) Force() ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("FORCE", "", ""))
	return a
}

func (a *Alter) Lock(lock ksql.IndexLockOption) ksql.AlterInterface {
	a.options.Append(table.NewEqAlterOption("LOCK", string(lock)))
	return a
}

func (a *Alter) OrderBy(columns ...string) ksql.AlterInterface {
	a.orders = append(a.orders, columns...)
	return a
}
