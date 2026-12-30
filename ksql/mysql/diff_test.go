package mysql

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/kovey/db-go/ksql/schema"
	ksql "github.com/kovey/db-go/v3"
)

type fakeScanner struct{}

func (fakeScanner) Scan(...any) error { return nil }

type fakeRow struct{}

func (fakeRow) Values() []any                                    { return []any{new(int)} }
func (fakeRow) Clone() ksql.RowInterface                         { return fakeRow{} }
func (fakeRow) WithConn(ksql.ConnectionInterface)                {}
func (fakeRow) Scan(ksql.ScanInterface, ksql.RowInterface) error { return nil }
func (fakeRow) Conn() ksql.ConnectionInterface                   { return nil }
func (fakeRow) Sharding(ksql.Sharding)                           {}

func TestBaseScanSetsEmptyFalse(t *testing.T) {
	b := &base{empty: true}
	if err := b.Scan(fakeScanner{}, fakeRow{}); err != nil {
		t.Fatalf("scan error: %v", err)
	}
	if b.empty {
		t.Fatal("empty should be false after scan")
	}
}

func col(name, typ string, length int, nullable bool) *Column {
	c := &Column{COLUMN_NAME: name, DATA_TYPE: typ, IS_NULLABLE: "NO"}
	if nullable {
		c.IS_NULLABLE = "YES"
	}
	if length > 0 {
		if typ == "varchar" {
			c.CHARACTER_MAXIMUM_LENGTH = sql.NullInt64{Int64: int64(length), Valid: true}
		} else {
			c.NUMERIC_PRECISION = sql.NullInt32{Int32: int32(length), Valid: true}
		}
	}
	return c
}

func idx(name, column string, seq, nonUnique int) *Index {
	return &Index{Key_name: name, Column_name: column, Seq_in_index: seq, Non_unique: nonUnique}
}

func TestCheckChangesDetectsDeletedColumn(t *testing.T) {
	from := NewTable(nil)
	from.SetColumns([]schema.ColumnInfoInterface{col("id", "int", 11, false)})
	to := NewTable(nil)
	to.SetColumns([]schema.ColumnInfoInterface{col("id", "int", 11, false), col("old_col", "varchar", 10, true)})

	changes := from.CheckChanges(to)
	if changes == nil || len(changes.Column().Deletes()) != 1 {
		t.Fatalf("expected 1 deleted column, got %#v", changes)
	}
	if changes.Column().Deletes()[0].Name() != "old_col" {
		t.Fatalf("unexpected deleted column: %s", changes.Column().Deletes()[0].Name())
	}
}

func TestDiffTableCreateCompositePrimaryAndNotNull(t *testing.T) {
	from := NewTable(nil)
	from.TABLE_NAME = "t"
	from.SetColumns([]schema.ColumnInfoInterface{
		col("a", "int", 11, false),
		col("b", "varchar", 10, true),
	})
	from.SetIndexes([]schema.IndexMetaInterface{
		idx("PRIMARY", "a", 1, 0),
		idx("PRIMARY", "b", 2, 0),
		idx("idx_a", "a", 1, 1),
	})

	op := DiffTable(context.Background(), from, nil)
	if op == nil {
		t.Fatal("diff should create table")
	}
	sqlStr := op.Prepare()
	for _, want := range []string{"`a` INT(11) NOT NULL", "`b` VARCHAR(10) NULL", "PRIMARY KEY (`a`, `b`)", "INDEX `idx_a` (`a`)"} {
		if !strings.Contains(sqlStr, want) {
			t.Fatalf("sql %q missing %q", sqlStr, want)
		}
	}
}

func TestDiffTableAlterDropColumnAndNotNull(t *testing.T) {
	from := NewTable(nil)
	from.TABLE_NAME = "t"
	from.SetColumns([]schema.ColumnInfoInterface{col("id", "int", 11, false)})
	to := NewTable(nil)
	to.TABLE_NAME = "t"
	to.SetColumns([]schema.ColumnInfoInterface{
		col("id", "int", 11, true),
		col("old_col", "varchar", 10, true),
	})

	if !from.HasChanged(to) {
		t.Fatal("expected changed")
	}
	op := DiffTable(context.Background(), from, to)
	if op == nil {
		t.Fatal("diff should alter table")
	}
	sqlStr := op.Prepare()
	for _, want := range []string{"DROP COLUMN", "`old_col`", "NOT NULL"} {
		if !strings.Contains(sqlStr, want) {
			t.Fatalf("sql %q missing %q", sqlStr, want)
		}
	}
}
