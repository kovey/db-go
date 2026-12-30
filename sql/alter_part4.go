package sql

import (
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/sql/table"
)

func (a *Alter) DisableKeys() ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("DISABLE", "KEYS", ""))
	return a
}

func (a *Alter) EnableKeys() ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("ENABLE", "KEYS", ""))
	return a
}

func (a *Alter) DiscardTablespace() ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("DISCARD", "TABLESPACE", ""))
	return a
}

func (a *Alter) ImportTablespace() ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("IMPORT", "TABLESPACE", ""))
	return a
}

func (a *Alter) ConvertToCharset(charset string, collate string) ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("CONVERT TO", "CHARACTER SET", charset))
	if collate != "" {
		a.options.Append(table.NewAlterOption("COLLATE", collate, ""))
	}
	return a
}

func (a *Alter) Options() ksql.TableOptionsInterface {
	return a.tableOptions
}

func (a *Alter) AddPartition(name string) ksql.PartitionDefinitionInterface {
	op := table.NewPartitionOperate(name)
	a.partitionOperates.Append(op)
	return op.Add()
}

func (a *Alter) CoalescePartition(number int) ksql.AlterInterface {
	op := table.NewPartitionOperate()
	op.Coalesce(number)
	a.partitionOperates.Append(op)
	return a
}

func (a *Alter) PartitionOperate(partitionNames ...string) ksql.PartitionOperateInterface {
	op := table.NewPartitionOperate(partitionNames...)
	a.partitionOperates.Append(op)
	return op
}
