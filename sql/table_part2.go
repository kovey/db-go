package sql

import (
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/sql/table"
)

func (ta *Table) AddTimestamp(column string) ksql.ColumnInterface {
	return ta.AddColumn(column, table.Type_Timestamp, 0, 0)
}

func (ta *Table) AddSmallInt(column string) ksql.ColumnInterface {
	return ta.AddColumn(column, table.Type_SmallInt, 3, 0)
}

func (ta *Table) AddTinyInt(column string) ksql.ColumnInterface {
	return ta.AddColumn(column, table.Type_TinyInt, 1, 0)
}

func (ta *Table) AddBigInt(column string) ksql.ColumnInterface {
	return ta.AddColumn(column, table.Type_BigInt, 20, 0)
}

func (ta *Table) AddInt(column string) ksql.ColumnInterface {
	return ta.AddColumn(column, table.Type_Int, 11, 0)
}

func (ta *Table) AddString(column string, length int) ksql.ColumnInterface {
	return ta.AddColumn(column, table.Type_VarChar, length, 0)
}

func (ta *Table) AddChar(column string, length int) ksql.ColumnInterface {
	return ta.AddColumn(column, table.Type_Char, length, 0)
}

func (ta *Table) AddColumn(column, t string, length, scale int, sets ...string) ksql.ColumnInterface {
	ct := table.ParseType(t, length, scale, sets...)
	if ct == nil {
		return nil
	}

	col := table.NewColumn(column, ct)
	ta.columns = append(ta.columns, col)
	return col
}

func (ta *Table) AddIndex(name string) ksql.TableIndexInterface {
	index := table.NewIndex(name)
	ta.indexes = append(ta.indexes, index)
	return index
}

func (ta *Table) AddPrimary(column string) ksql.TableIndexInterface {
	return ta.AddIndex("").Primary().Columns(column)
}

func (ta *Table) AddUnique(name string, columns ...string) ksql.TableIndexInterface {
	return ta.AddIndex(name).Unique().Columns(columns...)
}

func (ta *Table) Table(table string) ksql.CreateTableInterface {
	ta.table = table
	return ta
}

func (ta *Table) Options() ksql.TableOptionsInterface {
	return ta.options
}

func (ta *Table) PartitionOptions() ksql.PartitionOptionsInterface {
	if ta.partitionOptions == nil {
		ta.partitionOptions = &table.PartitionOptions{}
	}

	return ta.partitionOptions
}

func (ta *Table) Engine(engine string) ksql.CreateTableInterface {
	ta.options.Append(ksql.Table_Opt_Key_Engine, engine)
	return ta
}

func (ta *Table) Charset(charset string) ksql.CreateTableInterface {
	ta.options.Append(ksql.Table_Opt_Key_Character_Set, charset)
	return ta
}

func (ta *Table) Collate(collate string) ksql.CreateTableInterface {
	ta.options.Append(ksql.Table_Opt_Key_Collate, collate)
	return ta
}

func (ta *Table) Comment(comment string) ksql.CreateTableInterface {
	ta.options.Append(ksql.Table_Opt_Key_Comment, comment)
	return ta
}
