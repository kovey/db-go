package mysql

import (
	"context"
	"fmt"

	"github.com/kovey/db-go/ksql/schema"
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/db"
	"github.com/kovey/db-go/v3/sql"
)

func DiffSchema(ctx context.Context, from, to ksql.ConnectionInterface, fromDbname, toDbname string) ksql.SqlInterface {
	var schema = &Schema{base: &base{conn: from, empty: true}}
	if err := db.Build(schema).Table("information_schema.SCHEMATA").Columns(schema.Columns()...).Where("SCHEMA_NAME", "=", fromDbname).First(ctx); err != nil {
		return nil
	}

	if schema.empty {
		return nil
	}

	var toSchema = &Schema{base: &base{conn: to, empty: true}}
	if err := db.Build(toSchema).Table("information_schema.SCHEMATA").Columns(toSchema.Columns()...).Where("SCHEMA_NAME", "=", toDbname).First(ctx); err != nil {
		return nil
	}

	var op = sql.NewSchema()
	if toSchema.empty {
		op.Create().Charset(schema.Charset()).Collate(schema.Collation()).Schema(schema.Name())
		return op
	}

	if !schema.HasChanged(toSchema) {
		return nil
	}

	op.Alter().Schema(schema.Name())
	if schema.Charset() != toSchema.Charset() {
		op.Charset(schema.Charset())
	}
	if schema.Collation() != toSchema.Collation() {
		op.Collate(schema.Collation())
	}

	return op
}

func DiffTable(ctx context.Context, fromTable, toTable schema.TableInfoInterface) ksql.SqlInterface {
	if fromTable == nil {
		if toTable == nil {
			return nil
		}
		return sql.NewDropTable().Table(toTable.Name())
	}
	if toTable == nil {
		return buildCreateTable(fromTable)
	}
	if !fromTable.HasChanged(toTable) {
		return nil
	}
	return buildAlterTable(fromTable, toTable)
}

func buildCreateTable(fromTable schema.TableInfoInterface) ksql.SqlInterface {
	op := sql.NewTable().Table(fromTable.Name()).Engine(fromTable.Engine()).
		Charset(fromTable.Charset()).Collate(fromTable.Collation()).Comment(fromTable.Comment())
	for _, column := range fromTable.Fields() {
		c := op.AddColumn(column.Name(), column.Type(), column.Length(), column.Scale()).Comment(column.Comment())
		applyColumnOptions(c, column)
	}
	for _, index := range fromTable.Indexes() {
		addCreateIndex(op, index)
	}
	return op
}

func applyColumnOptions(c ksql.ColumnInterface, column schema.ColumnInfoInterface) {
	if column.AutoIncrement() {
		c.AutoIncrement()
	}
	if column.HasDefault() {
		c.Default(column.Default())
	}
	if column.Nullable() {
		c.Nullable()
		return
	}
	c.NotNullable()
}

func addCreateIndex(op ksql.CreateTableInterface, index schema.IndexInfoInterface) {
	switch index.Type() {
	case ksql.Index_Type_Primary:
		op.AddIndex("").Primary().Columns(index.Columns()...)
	case ksql.Index_Type_Unique:
		op.AddUnique(index.Name(), index.Columns()...)
	case ksql.Index_Type_Foreign:
		op.AddIndex(index.Name()).Type(index.Type()).Columns(index.Columns()...).Foreign()
	default:
		op.AddIndex(index.Name()).Type(index.Type()).Columns(index.Columns()...)
	}
}

func buildAlterTable(fromTable, toTable schema.TableInfoInterface) ksql.SqlInterface {
	op := sql.NewAlter().Table(toTable.Name())
	applyTableOptions(op, fromTable, toTable)
	changes := fromTable.CheckChanges(toTable)
	if changes == nil {
		return op
	}
	if changes.Index() != nil {
		applyAlterIndexes(op, changes.Index())
	}
	if changes.Column() != nil {
		applyAlterColumns(op, changes.Column())
	}
	return op
}

func applyTableOptions(op ksql.AlterInterface, fromTable, toTable schema.TableInfoInterface) {
	if fromTable.Engine() != toTable.Engine() {
		op.Engine(fromTable.Engine())
	}
	if fromTable.Charset() != toTable.Charset() {
		op.Charset(fromTable.Charset())
	}
	if fromTable.Collation() != toTable.Collation() {
		op.Collate(fromTable.Collation())
	}
	if fromTable.Comment() != toTable.Comment() {
		op.Comment(fromTable.Comment())
	}
}

func applyAlterIndexes(op ksql.AlterInterface, changes schema.IndexChangedInterface) {
	for _, index := range changes.Adds() {
		addAlterIndex(op, index)
	}
	for _, index := range changes.Deletes() {
		op.DropIndex(index.Name())
	}
}

func addAlterIndex(op ksql.AlterInterface, index schema.IndexInfoInterface) {
	switch index.Type() {
	case ksql.Index_Type_Primary:
		op.AddPrimary(index.Columns()...)
	case ksql.Index_Type_Unique:
		op.AddUnique(index.Name(), index.Columns()...)
	case ksql.Index_Type_Foreign:
		op.AddIndex(index.Name()).Type(index.Type()).Columns(index.Columns()...).Foreign()
	default:
		op.AddIndex(index.Name()).Type(index.Type()).Columns(index.Columns()...)
	}
}

func applyAlterColumns(op ksql.AlterInterface, changes schema.ColumnChangedInterface) {
	for _, column := range changes.Adds() {
		c := op.AddColumn(column.Name(), column.Type(), column.Length(), column.Scale()).Comment(column.Comment())
		applyColumnOptions(c, column)
	}
	for _, change := range changes.Changes() {
		column := change.New()
		c := op.ChangeColumn(change.Old().Name()).New(column.Name(), column.Type(), column.Length(), column.Scale()).Comment(column.Comment())
		applyColumnOptions(c, column)
	}
	for _, del := range changes.Deletes() {
		op.DropColumnIfExists(del.Name())
	}
}

func Tables(ctx context.Context, conn ksql.ConnectionInterface, dbname string) ([]schema.TableInfoInterface, error) {
	var fromTable *Table
	var tables []*Table
	if err := db.Rows(&tables).WithConn(conn).Table("information_schema.TABLES").Columns(fromTable.Columns()...).Where("TABLE_SCHEMA", "=", dbname).All(ctx); err != nil {
		return nil, err
	}

	tmp := make([]schema.TableInfoInterface, len(tables))
	for i, t := range tables {
		fmt.Print(".")
		if err := _tableInfo(ctx, conn, dbname, t.Name(), t); err != nil {
			return nil, err
		}

		tmp[i] = t
	}
	fmt.Println("")
	return tmp, nil
}

func _tableInfo(ctx context.Context, conn ksql.ConnectionInterface, dbname, table string, tableModel *Table) error {
	var columns []*Column
	var column *Column
	if err := db.Rows(&columns).WithConn(conn).Table("information_schema.COLUMNS").Columns(column.Columns()...).Where("TABLE_SCHEMA", "=", dbname).Where("TABLE_NAME", "=", table).All(ctx); err != nil {
		return err
	}

	tmp := make([]schema.ColumnInfoInterface, len(columns))
	for i, column := range columns {
		tmp[i] = column
	}

	tableModel.SetColumns(tmp)

	raw := sql.Raw("SHOW INDEX FROM `" + table + "`")
	var indexs []*Index
	if err := db.QueryRawBy(ctx, conn, raw, &indexs); err != nil {
		return err
	}

	tmpIndexes := make([]schema.IndexMetaInterface, len(indexs))
	for i, index := range indexs {
		tmpIndexes[i] = index
	}

	tableModel.SetIndexes(tmpIndexes)
	return nil
}
