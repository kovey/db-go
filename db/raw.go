package db

import (
	"context"
	"database/sql"
	"errors"
	ksql "github.com/kovey/db-go/v3"
)

var (
	Err_Sql_Not_Delete = errors.New("sql not delete")
	Err_Sql_Not_Update = errors.New("sql not update")
	Err_Sql_Not_Insert = errors.New("sql not insert")
	Err_Sql_Not_Query  = errors.New("sql not query")
	Err_Sql_Not_Exec   = errors.New("sql not exec")
)

func InsertRawBy(ctx context.Context, conn ksql.ConnectionInterface, raw ksql.ExpressInterface) (int64, error) {
	if conn == nil {
		return 0, Err_Database_Not_Initialized
	}
	if raw.Type() != ksql.Sql_Type_Insert {
		return 0, _errRaw(Err_Sql_Not_Insert, raw)
	}

	result, err := conn.ExecRaw(ctx, raw)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	return id, _errRaw(err, raw)
}

func InsertRaw(ctx context.Context, raw ksql.ExpressInterface) (int64, error) {
	conn, err := defaultConn()
	if err != nil {
		return 0, err
	}
	return InsertRawBy(ctx, conn, raw)
}

func UpdateRawBy(ctx context.Context, conn ksql.ConnectionInterface, raw ksql.ExpressInterface) (int64, error) {
	if conn == nil {
		return 0, Err_Database_Not_Initialized
	}
	if raw.Type() != ksql.Sql_Type_Update {
		return 0, _errRaw(Err_Sql_Not_Update, raw)
	}

	result, err := conn.ExecRaw(ctx, raw)
	if err != nil {
		return 0, err
	}

	id, err := result.RowsAffected()
	return id, _errRaw(err, raw)
}

func UpdateRaw(ctx context.Context, raw ksql.ExpressInterface) (int64, error) {
	conn, err := defaultConn()
	if err != nil {
		return 0, err
	}
	return UpdateRawBy(ctx, conn, raw)
}

func DeleteRawBy(ctx context.Context, conn ksql.ConnectionInterface, raw ksql.ExpressInterface) (int64, error) {
	if conn == nil {
		return 0, Err_Database_Not_Initialized
	}
	if raw.Type() != ksql.Sql_Type_Delete {
		return 0, _errRaw(Err_Sql_Not_Delete, raw)
	}

	result, err := conn.ExecRaw(ctx, raw)
	if err != nil {
		return 0, err
	}

	id, err := result.RowsAffected()
	return id, _errRaw(err, raw)
}

func DeleteRaw(ctx context.Context, raw ksql.ExpressInterface) (int64, error) {
	conn, err := defaultConn()
	if err != nil {
		return 0, err
	}
	return DeleteRawBy(ctx, conn, raw)
}

func QueryRawBy[T ksql.RowInterface](ctx context.Context, conn ksql.ConnectionInterface, raw ksql.ExpressInterface, models *[]T) error {
	if conn == nil {
		return Err_Database_Not_Initialized
	}
	if models == nil {
		return errors.New("models slice is nil")
	}
	if raw.IsExec() {
		return _errRaw(Err_Sql_Not_Query, raw)
	}

	cc := NewContext(ctx)
	cc.RawSqlLogStart(raw)
	defer cc.SqlLogEnd()

	stmt, err := conn.PrepareRaw(cc, raw)
	if err != nil {
		return err
	}
	defer stmt.Close()

	rows, err := stmt.QueryContext(cc, raw.Binds()...)
	if err != nil {
		return _errRaw(err, raw)
	}

	defer rows.Close()

	*models = (*models)[:0]
	var m T
	for rows.Next() {
		tmp := m.Clone()
		if tmp == nil {
			return errors.New("model clone returned nil")
		}
		if err := tmp.Scan(rows, tmp); err != nil {
			return _errRaw(err, raw)
		}

		model, ok := tmp.(T)
		if !ok {
			return Err_Model_Type_Mismatch
		}

		model.WithConn(conn)
		*models = append(*models, model)
	}
	if err := rows.Err(); err != nil {
		return _errRaw(err, raw)
	}

	return nil
}

func QueryRaw[T ksql.RowInterface](ctx context.Context, raw ksql.ExpressInterface, models *[]T) error {
	conn, err := defaultConn()
	if err != nil {
		return err
	}
	return QueryRawBy(ctx, conn, raw, models)
}

func QueryRowRawBy[T ksql.RowInterface](ctx context.Context, conn ksql.ConnectionInterface, raw ksql.ExpressInterface, model T) error {
	if conn == nil {
		return Err_Database_Not_Initialized
	}
	if any(model) == nil {
		return errors.New("model is nil")
	}
	if raw.IsExec() {
		return _errRaw(Err_Sql_Not_Query, raw)
	}

	cc := NewContext(ctx)
	cc.RawSqlLogStart(raw)
	defer cc.SqlLogEnd()

	stmt, err := conn.PrepareRaw(cc, raw)
	if err != nil {
		return err
	}
	defer stmt.Close()

	row := stmt.QueryRowContext(cc, raw.Binds()...)
	if err := row.Err(); err != nil {
		return _errRaw(err, raw)
	}

	if err := model.Scan(row, model); err != nil {
		if err == sql.ErrNoRows {
			model.WithConn(conn)
			return nil
		}

		return _errRaw(err, raw)
	}

	model.WithConn(conn)
	return nil
}

func QueryRowRaw[T ksql.RowInterface](ctx context.Context, raw ksql.ExpressInterface, model T) error {
	if conn := model.Conn(); conn != nil {
		return QueryRowRawBy(ctx, conn, raw, model)
	}
	conn, err := defaultConn()
	if err != nil {
		return err
	}
	return QueryRowRawBy(ctx, conn, raw, model)
}

func _hasRaw(ctx context.Context, conn ksql.ConnectionInterface, raw ksql.ExpressInterface) (bool, error) {
	cc := NewContext(ctx)
	cc.RawSqlLogStart(raw)
	defer cc.SqlLogEnd()

	stmt, err := conn.PrepareRaw(cc, raw)
	if err != nil {
		return false, err
	}
	defer stmt.Close()

	rows, err := stmt.QueryContext(cc, raw.Binds()...)
	if err != nil {
		return false, _errRaw(err, raw)
	}

	defer rows.Close()
	if rows.Next() {
		return true, nil
	}
	if err := rows.Err(); err != nil {
		return false, _errRaw(err, raw)
	}
	return false, nil
}

func HasTableBy(ctx context.Context, conn ksql.ConnectionInterface, table string) (bool, error) {
	if conn == nil {
		return false, Err_Database_Not_Initialized
	}
	raw := Raw("SHOW TABLES LIKE '" + escapeSQLString(table) + "'")
	return _hasRaw(ctx, conn, raw)
}

func HasTable(ctx context.Context, table string) (bool, error) {
	conn, err := defaultConn()
	if err != nil {
		return false, err
	}
	return HasTableBy(ctx, conn, table)
}

func HasColumnBy(ctx context.Context, conn ksql.ConnectionInterface, table, column string) (bool, error) {
	if conn == nil {
		return false, Err_Database_Not_Initialized
	}
	raw := Raw("SHOW COLUMNS FROM `" + escapeIdentifier(table) + "` LIKE '" + escapeSQLString(column) + "'")
	return _hasRaw(ctx, conn, raw)
}

func HasColumn(ctx context.Context, table, column string) (bool, error) {
	conn, err := defaultConn()
	if err != nil {
		return false, err
	}
	return HasColumnBy(ctx, conn, table, column)
}

func HasIndexBy(ctx context.Context, conn ksql.ConnectionInterface, table, index string) (bool, error) {
	if conn == nil {
		return false, Err_Database_Not_Initialized
	}
	raw := Raw("SHOW INDEX FROM `"+escapeIdentifier(table)+"` WHERE Key_name = ?", index)
	return _hasRaw(ctx, conn, raw)
}
