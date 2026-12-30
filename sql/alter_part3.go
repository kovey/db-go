package sql

import (
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/sql/table"
)

func (a *Alter) AddChar(column string, length int) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Char, length, 0)
}

func (u *Alter) AddColumn(column, t string, length, scale int, sets ...string) ksql.ColumnInterface {
	add := table.NewAddColumn()
	col := add.Column(column, t, length, scale, sets...)
	if col != nil {
		u.options.Append(add)
	}
	return col
}

func (u *Alter) AddColumnBy(column, t string, length, scale int, sets ...string) ksql.TableAddColumnInterface {
	add := table.NewAddColumn()
	if add.Column(column, t, length, scale, sets...) != nil {
		u.options.Append(add)
	}
	return add
}

func (u *Alter) DropColumn(column string) ksql.AlterInterface {
	d := table.NewAlterOption("DROP", "COLUMN", column).IsField()
	u.options.Append(d)
	return u
}

func (u *Alter) DropColumnIfExists(column string) ksql.AlterInterface {
	d := table.NewAlterOption("DROP", "COLUMN IF EXISTS", column).IsField()
	u.options.Append(d)
	return u
}

func (u *Alter) Comment(comment string) ksql.AlterInterface {
	u.tableOptions.Append(ksql.Table_Opt_Key_Comment, comment)
	return u
}

func (u *Alter) Charset(charset string) ksql.AlterInterface {
	u.tableOptions.Append(ksql.Table_Opt_Key_Character_Set, charset)
	return u
}

func (u *Alter) Collate(collate string) ksql.AlterInterface {
	u.tableOptions.Append(ksql.Table_Opt_Key_Collate, collate)
	return u
}

func (u *Alter) Engine(engine string) ksql.AlterInterface {
	u.tableOptions.Append(ksql.Table_Opt_Key_Engine, engine)
	return u
}

func (a *Alter) AddForeign(name string, columns ...string) ksql.TableIndexInterface {
	add := table.NewAddIndex(name)
	add.Index().Foreign().Columns(columns...)
	a.options.Append(add)
	return add.Index()
}

func (a *Alter) AddUnique(name string, columns ...string) ksql.TableIndexInterface {
	add := table.NewAddIndex(name)
	add.Index().Unique().Columns(columns...)
	a.options.Append(add)
	return add.Index()
}

func (a *Alter) AddPrimary(columns ...string) ksql.AlterInterface {
	add := table.NewAddIndex("")
	add.Index().Primary().Columns(columns...)
	a.options.Append(add)
	return a
}

func (a *Alter) Default(charset, collate string) ksql.AlterInterface {
	d := &table.DefaultAlterOption{}
	if charset != "" {
		d.Option("CHARACTER SET", charset)
	}

	if collate != "" {
		d.Option("COLLATE", collate)
	}

	if !d.Empty() {
		a.options.Append(d)
	}
	return a
}

func (a *Alter) Rename(as string) ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("RENAME", "AS", as).IsField())
	return a
}

func (a *Alter) RenameTo(to string) ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("RENAME", "TO", to).IsField())
	return a
}

func (a *Alter) RenameColumn(oldName, newName string) ksql.AlterInterface {
	rc := &table.RenameColumn{}
	rc.Old(oldName).New(newName)
	a.options.Append(rc)
	return a
}

func (a *Alter) RenameKey(oldName, newName string) ksql.AlterInterface {
	rc := &table.RenameIndex{}
	rc.Old(oldName).New(newName).Type(ksql.Index_Sub_Type_Key)
	a.options.Append(rc)
	return a
}

func (a *Alter) RenameIndex(oldName, newName string) ksql.AlterInterface {
	rc := &table.RenameIndex{}
	rc.Old(oldName).New(newName).Type(ksql.Index_Sub_Type_Index)
	a.options.Append(rc)
	return a
}

func (a *Alter) WithValidation() ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("WITH", "VALIDATION", ""))
	return a
}

func (a *Alter) WithoutValidation() ksql.AlterInterface {
	a.options.Append(table.NewAlterOption("WITHOUT", "VALIDATION", ""))
	return a
}
