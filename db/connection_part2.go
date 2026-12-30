package db

import (
	"context"
	"database/sql"
	ksql "github.com/kovey/db-go/v3"
	"strings"
)

func (c *Connection) ExecRaw(ctx context.Context, raw ksql.ExpressInterface) (sql.Result, error) {
	if !raw.IsExec() {
		return nil, _errRaw(Err_Sql_Not_Exec, raw)
	}

	cc := NewContext(ctx)
	cc.RawSqlLogStart(raw)
	defer cc.SqlLogEnd()

	stmt, err := c.PrepareRaw(cc, raw)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	result, err := stmt.ExecContext(cc, raw.Binds()...)
	return result, _errRaw(err, raw)
}

func (c *Connection) InTransaction() bool {
	return c.tx != nil
}

func (c *Connection) ScanRaw(ctx context.Context, raw ksql.ExpressInterface, data ...any) error {
	if raw.IsExec() {
		return _errRaw(Err_Sql_Not_Query, raw)
	}

	cc := NewContext(ctx)
	cc.RawSqlLogStart(raw)
	defer cc.SqlLogEnd()

	stmt, err := c.PrepareRaw(cc, raw)
	if err != nil {
		return err
	}
	defer stmt.Close()

	row := stmt.QueryRowContext(cc, raw.Binds()...)
	if row.Err() != nil {
		return _errRaw(row.Err(), raw)
	}

	if err := row.Scan(data...); err != nil {
		if err == sql.ErrNoRows {
			return nil
		}

		return _errRaw(err, raw)
	}

	return nil
}

func (c *Connection) Scan(ctx context.Context, query ksql.QueryInterface, data ...any) error {
	cc := NewContext(ctx)
	cc.SqlLogStart(query)
	defer cc.SqlLogEnd()

	stmt, err := c.Prepare(cc, query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	row := stmt.QueryRowContext(cc, query.Binds()...)
	if err := row.Err(); err != nil {
		return _err(err, query)
	}

	if err := row.Scan(data...); err != nil {
		if err == sql.ErrNoRows {
			return nil
		}

		return _err(err, query)
	}

	return nil
}

func escapeSavePoint(point string) string {
	return strings.ReplaceAll(point, "`", "``")
}
