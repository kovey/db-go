package db

import (
	"context"
	"database/sql"
	ksql "github.com/kovey/db-go/v3"
	"strings"
)

func HasIndex(ctx context.Context, table, index string) (bool, error) {
	conn, err := defaultConn()
	if err != nil {
		return false, err
	}
	return HasIndexBy(ctx, conn, table, index)
}

func ExecRaw(ctx context.Context, raw ksql.ExpressInterface) (sql.Result, error) {
	conn, err := defaultConn()
	if err != nil {
		return nil, err
	}
	return conn.ExecRaw(ctx, raw)
}

func ExecRawBy(ctx context.Context, conn ksql.ConnectionInterface, raw ksql.ExpressInterface) (sql.Result, error) {
	if conn == nil {
		return nil, Err_Database_Not_Initialized
	}
	return conn.ExecRaw(ctx, raw)
}

func DoBy(ctx context.Context, conn ksql.ConnectionInterface, raws ...ksql.ExpressInterface) (int64, error) {
	if conn == nil {
		return 0, Err_Database_Not_Initialized
	}
	do := NewDo()
	for _, raw := range raws {
		do.Do(raw)
	}

	return conn.Exec(ctx, do)
}

func Do(ctx context.Context, raws ...ksql.ExpressInterface) (int64, error) {
	conn, err := defaultConn()
	if err != nil {
		return 0, err
	}
	return DoBy(ctx, conn, raws...)
}

func escapeSQLString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, `'`, `''`)
}
