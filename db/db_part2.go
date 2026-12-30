package db

import (
	"context"
	"database/sql"
	"errors"
	ksql "github.com/kovey/db-go/v3"
)

func Delete(ctx context.Context, table string, where ksql.WhereInterface) (int64, error) {
	conn, err := defaultConn()
	if err != nil {
		return 0, err
	}
	return DeleteBy(ctx, conn, table, where)
}

func ExecBy(ctx context.Context, conn ksql.ConnectionInterface, op ksql.SqlInterface) (int64, error) {
	if conn == nil {
		return 0, Err_Database_Not_Initialized
	}
	return conn.Exec(ctx, op)
}

func Exec(ctx context.Context, op ksql.SqlInterface) (int64, error) {
	conn, err := defaultConn()
	if err != nil {
		return 0, err
	}
	return ExecBy(ctx, conn, op)
}

func QueryBy[T ksql.RowInterface](ctx context.Context, conn ksql.ConnectionInterface, op ksql.QueryInterface, models *[]T) error {
	if conn == nil {
		return Err_Database_Not_Initialized
	}
	if models == nil {
		return errors.New("models slice is nil")
	}
	cc := NewContext(ctx)
	cc.SqlLogStart(op)
	defer cc.SqlLogEnd()

	stmt, err := conn.Prepare(cc, op)
	if err != nil {
		return err
	}
	defer stmt.Close()

	rows, err := stmt.QueryContext(cc, op.Binds()...)
	if err != nil {
		return _err(err, op)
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
			return _err(err, op)
		}

		tmp.Sharding(op.GetSharding())
		model, ok := tmp.(T)
		if !ok {
			return Err_Model_Type_Mismatch
		}

		model.WithConn(conn)
		if notifier, ok := op.(interface{ NotifyRow(ksql.RowInterface) }); ok {
			notifier.NotifyRow(model)
		}
		*models = append(*models, model)
	}
	if err := rows.Err(); err != nil {
		return _err(err, op)
	}

	return nil
}

func Query[T ksql.RowInterface](ctx context.Context, op ksql.QueryInterface, models *[]T) error {
	conn, err := defaultConn()
	if err != nil {
		return err
	}
	return QueryBy(ctx, conn, op, models)
}

func QueryRowBy[T ksql.RowInterface](ctx context.Context, conn ksql.ConnectionInterface, op ksql.QueryInterface, model T) error {
	if conn == nil {
		return Err_Database_Not_Initialized
	}
	if any(model) == nil {
		return errors.New("model is nil")
	}
	cc := NewContext(ctx)
	cc.SqlLogStart(op)
	defer cc.SqlLogEnd()

	stmt, err := conn.Prepare(cc, op)
	if err != nil {
		return err
	}
	defer stmt.Close()

	row := stmt.QueryRowContext(cc, op.Binds()...)
	if err := row.Err(); err != nil {
		return _err(err, op)
	}

	if err := model.Scan(row, model); err != nil {
		if err == sql.ErrNoRows {
			model.WithConn(conn)
			return nil
		}

		return _err(err, op)
	}

	model.WithConn(conn)
	model.Sharding(op.GetSharding())
	return nil
}

func QueryRow[T ksql.RowInterface](ctx context.Context, op ksql.QueryInterface, model T) error {
	if conn := model.Conn(); conn != nil {
		return QueryRowBy(ctx, conn, op, model)
	}
	conn, err := defaultConn()
	if err != nil {
		return err
	}
	return QueryRowBy(ctx, conn, op, model)
}

func TransactionBy(ctx context.Context, options *sql.TxOptions, call func(ctx context.Context, db ksql.ConnectionInterface) error) ksql.TxError {
	conn, err := defaultConn()
	if err != nil {
		return &TxErr{beginErr: err}
	}
	return conn.Clone().TransactionBy(ctx, options, call)
}

func Transaction(ctx context.Context, call func(ctx context.Context, db ksql.ConnectionInterface) error) ksql.TxError {
	return TransactionBy(ctx, nil, call)
}

func Find[T FindType](ctx context.Context, model ksql.ModelInterface, id T) error {
	conn, err := defaultConn()
	if err != nil {
		return err
	}
	return FindWith(ctx, conn, model, id)
}

func FindWith[T FindType](ctx context.Context, conn ksql.ConnectionInterface, model ksql.ModelInterface, id T) error {
	if conn == nil {
		return Err_Database_Not_Initialized
	}
	query := NewQuery()
	query.Table(model.Table()).Columns(model.Columns()...).Where(model.PrimaryId(), "=", id)
	return QueryRowBy(ctx, conn, query, model)
}

func FindBy(ctx context.Context, model ksql.ModelInterface, call func(query ksql.QueryInterface)) error {
	conn, err := defaultConn()
	if err != nil {
		return err
	}
	return FindByWith(ctx, conn, model, call)
}

func FindByWith(ctx context.Context, conn ksql.ConnectionInterface, model ksql.ModelInterface, call func(query ksql.QueryInterface)) error {
	if conn == nil {
		return Err_Database_Not_Initialized
	}
	query := NewQuery()
	query.Table(model.Table()).Columns(model.Columns()...)
	call(query)
	return QueryRowBy(ctx, conn, query, model)
}

func LockShare[T FindType](ctx context.Context, conn ksql.ConnectionInterface, model ksql.ModelInterface, id T) error {
	if conn == nil || !conn.InTransaction() {
		return Err_Not_In_Transaction
	}

	query := NewQuery()
	query.Table(model.Table()).Columns(model.Columns()...).Where(model.PrimaryId(), "=", id).For().Share()
	return QueryRowBy(ctx, conn, query, model)
}

func LockByShare(ctx context.Context, conn ksql.ConnectionInterface, model ksql.ModelInterface, call func(query ksql.QueryInterface)) error {
	if conn == nil || !conn.InTransaction() {
		return Err_Not_In_Transaction
	}

	query := NewQuery()
	query.Table(model.Table()).Columns(model.Columns()...).For().Share()
	call(query)
	return QueryRowBy(ctx, conn, query, model)
}

func Lock[T FindType](ctx context.Context, conn ksql.ConnectionInterface, model ksql.ModelInterface, id T) error {
	if conn == nil || !conn.InTransaction() {
		return Err_Not_In_Transaction
	}

	query := NewQuery()
	query.Table(model.Table()).Columns(model.Columns()...).Where(model.PrimaryId(), "=", id).For().Update()
	return QueryRowBy(ctx, conn, query, model)
}

func LockBy(ctx context.Context, conn ksql.ConnectionInterface, model ksql.ModelInterface, call func(query ksql.QueryInterface)) error {
	if conn == nil || !conn.InTransaction() {
		return Err_Not_In_Transaction
	}

	query := NewQuery()
	query.Table(model.Table()).Columns(model.Columns()...).For().Update()
	call(query)
	return QueryRowBy(ctx, conn, query, model)
}

func Table(ctx context.Context, table string, call func(table ksql.TableInterface)) error {
	ta := NewTable().Table(table).Alter()
	call(ta)
	return ta.Exec(ctx)
}

func Create(ctx context.Context, table string, call func(table ksql.TableInterface)) error {
	ta := NewTable().Table(table).Create()
	call(ta)
	return ta.Exec(ctx)
}

func DropTableBy(ctx context.Context, conn ksql.ConnectionInterface, table string) error {
	if conn == nil {
		return Err_Database_Not_Initialized
	}
	op := NewDropTable().Table(table)
	_, err := conn.Exec(ctx, op)
	return err
}
