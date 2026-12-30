package db

import (
	"context"
	"database/sql"
	ksql "github.com/kovey/db-go/v3"
	"strings"
)

func DropTable(ctx context.Context, table string) error {
	conn, err := defaultConn()
	if err != nil {
		return err
	}
	return DropTableBy(ctx, conn, table)
}

func DropTableIfExistsBy(ctx context.Context, conn ksql.ConnectionInterface, table string) error {
	if conn == nil {
		return Err_Database_Not_Initialized
	}
	op := NewDropTable().Table(table).IfExists()
	_, err := conn.Exec(ctx, op)
	return err
}

func DropTableIfExists(ctx context.Context, table string) error {
	conn, err := defaultConn()
	if err != nil {
		return err
	}
	return DropTableIfExistsBy(ctx, conn, table)
}

func escapeIdentifier(name string) string {
	return strings.ReplaceAll(name, "`", "``")
}

func ShowDDLBy(ctx context.Context, conn ksql.ConnectionInterface, table string) (string, error) {
	if conn == nil {
		return "", Err_Database_Not_Initialized
	}
	var tableName *string
	var ddl *string
	if err := conn.ScanRaw(ctx, Raw("SHOW CREATE TABLE `"+escapeIdentifier(table)+"`"), &tableName, &ddl); err != nil {
		return "", err
	}
	if ddl == nil {
		return "", sql.ErrNoRows
	}

	return *ddl, nil
}

func ShowDDL(ctx context.Context, table string) (string, error) {
	conn, err := defaultConn()
	if err != nil {
		return "", err
	}
	return ShowDDLBy(ctx, conn, table)
}

func ScanBy(ctx context.Context, conn ksql.ConnectionInterface, query ksql.QueryInterface, vals ...any) error {
	if conn == nil {
		return Err_Database_Not_Initialized
	}
	return conn.Scan(ctx, query, vals...)
}

func Scan(ctx context.Context, query ksql.QueryInterface, vals ...any) error {
	conn, err := defaultConn()
	if err != nil {
		return err
	}
	return ScanBy(ctx, conn, query, vals...)
}
