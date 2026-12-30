package db

import (
	"context"
	ksql "github.com/kovey/db-go/v3"
)

func (ta *TableBuilder) AddSmallInt(column string) ksql.ColumnInterface {
	if ta.alterMode {
		return ta.alter.AddSmallInt(column)
	}

	if ta.createMode {
		return ta.create.AddSmallInt(column)
	}

	return nil
}

func (ta *TableBuilder) AddTinyInt(column string) ksql.ColumnInterface {
	if ta.alterMode {
		return ta.alter.AddTinyInt(column)
	}

	if ta.createMode {
		return ta.create.AddTinyInt(column)
	}

	return nil
}

func (ta *TableBuilder) AddBigInt(column string) ksql.ColumnInterface {
	if ta.alterMode {
		return ta.alter.AddBigInt(column)
	}

	if ta.createMode {
		return ta.create.AddBigInt(column)
	}

	return nil
}

func (ta *TableBuilder) AddInt(column string) ksql.ColumnInterface {
	if ta.alterMode {
		return ta.alter.AddInt(column)
	}

	if ta.createMode {
		return ta.create.AddInt(column)
	}

	return nil
}

func (ta *TableBuilder) AddString(column string, length int) ksql.ColumnInterface {
	if ta.alterMode {
		return ta.alter.AddString(column, length)
	}

	if ta.createMode {
		return ta.create.AddString(column, length)
	}

	return nil
}

func (ta *TableBuilder) AddChar(column string, length int) ksql.ColumnInterface {
	if ta.alterMode {
		return ta.alter.AddChar(column, length)
	}

	if ta.createMode {
		return ta.create.AddChar(column, length)
	}

	return nil
}

func (ta *TableBuilder) AddColumn(column, t string, length, scale int, sets ...string) ksql.ColumnInterface {
	if ta.alterMode {
		return ta.alter.AddColumn(column, t, length, scale, sets...)
	}

	if ta.createMode {
		return ta.create.AddColumn(column, t, length, scale, sets...)
	}

	return nil
}

func (ta *TableBuilder) DropColumn(column string) ksql.TableInterface {
	if !ta.alterMode {
		return ta
	}

	ta.alter.DropColumn(column)
	return ta
}

func (ta *TableBuilder) DropColumnIfExists(column string) ksql.TableInterface {
	if !ta.alterMode {
		return ta
	}

	ta.alter.DropColumnIfExists(column)
	return ta
}

func (ta *TableBuilder) AddIndex(name string) ksql.TableIndexInterface {
	if ta.alterMode {
		return ta.alter.AddIndex(name)
	}

	if ta.createMode {
		return ta.create.AddIndex(name)
	}

	return nil
}

func (ta *TableBuilder) DropIndex(name string) ksql.TableInterface {
	if !ta.alterMode {
		return ta
	}

	ta.alter.DropIndex(name)
	return ta
}

func (ta *TableBuilder) Table(table string) ksql.TableInterface {
	ta.table = table
	if ta.alterMode {
		ta.alter.Table(table)
		return ta
	}

	if ta.createMode {
		ta.create.Table(table)
	}

	return ta
}

func (ta *TableBuilder) ChangeColumn(oldColumn, newColumn, t string, length, scale int, sets ...string) ksql.ColumnInterface {
	if !ta.alterMode {
		return nil
	}

	return ta.alter.ChangeColumn(oldColumn).New(newColumn, t, length, scale, sets...)
}

func (t *TableBuilder) Exec(ctx context.Context) error {
	var op ksql.SqlInterface
	if t.alterMode {
		op = t.alter
	}
	if t.createMode {
		op = t.create
	}
	if op == nil {
		return Err_Un_Support_Operate
	}

	if t.conn != nil {
		_, err := t.conn.Exec(ctx, op)
		return err
	}

	_, err := Exec(ctx, op)
	return err
}

func (t *TableBuilder) Engine(engine string) ksql.TableInterface {
	if t.createMode {
		t.create.Engine(engine)
		return t
	}

	if t.alterMode {
		t.alter.Engine(engine)
	}

	return t
}

func (t *TableBuilder) Charset(charset string) ksql.TableInterface {
	if t.createMode {
		t.create.Charset(charset)
		return t
	}

	if t.alterMode {
		t.alter.Charset(charset)
	}

	return t
}

func (t *TableBuilder) Collate(collate string) ksql.TableInterface {
	if t.createMode {
		t.create.Collate(collate)
		return t
	}

	if t.alterMode {
		t.alter.Collate(collate)
	}

	return t
}

func (t *TableBuilder) Comment(comment string) ksql.TableInterface {
	if t.createMode {
		t.create.Comment(comment)
		return t
	}

	if t.alterMode {
		t.alter.Comment(comment)
		return t
	}

	return t
}

func (t *TableBuilder) AddUnique(name string, columns ...string) ksql.TableInterface {
	if t.createMode {
		t.create.AddUnique(name, columns...)
		return t
	}

	if t.alterMode {
		t.alter.AddUnique(name, columns...)
		return t
	}

	return t
}

func (t *TableBuilder) AddPrimary(column string) ksql.TableInterface {
	if t.createMode {
		t.create.AddPrimary(column)
		return t
	}

	if t.alterMode {
		t.alter.AddPrimary(column)
		return t
	}

	return t
}
