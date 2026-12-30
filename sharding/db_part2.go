package sharding

import (
	"context"
	"database/sql"
	"fmt"
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/db"
)

func FindByWith(ctx context.Context, conn ConnectionInterface, model ModelInterface, call func(query ksql.QueryInterface)) error {
	if conn == nil {
		return db.Err_Database_Not_Initialized
	}
	query := db.NewQuery()
	query.Table(model.Table()).Columns(model.Columns()...)
	call(query)
	return db.QueryRowBy(ctx, conn.Get(model.Key()), query, model)
}

func Transaction(ctx context.Context, keys []any, call func(ctx context.Context, conn ConnectionInterface) error) ksql.TxError {
	return TransactionBy(ctx, keys, nil, call)
}

func TransactionBy(ctx context.Context, keys []any, options *sql.TxOptions, call func(ctx context.Context, conn ConnectionInterface) error) ksql.TxError {
	conn, err := defaultSharding()
	if err != nil {
		return newTxErr().AppendBegin(err, nil)
	}
	return conn.Clone().TransactionBy(ctx, keys, options, call)
}

func Lock[T db.FindType](ctx context.Context, conn ConnectionInterface, model ModelInterface, id T) error {
	if conn == nil || !conn.InTransaction() {
		return fmt.Errorf("%s on key %v", db.Err_Not_In_Transaction, model.Key())
	}

	query := db.NewQuery()
	query.Table(model.Table()).Columns(model.Columns()...).Where(model.PrimaryId(), "=", id).For().Update()
	return db.QueryRowBy(ctx, conn.Get(model.Key()), query, model)
}

func LockBy(ctx context.Context, conn ConnectionInterface, model ModelInterface, call func(query ksql.QueryInterface)) error {
	if conn == nil || !conn.InTransaction() {
		return fmt.Errorf("%s on key %v", db.Err_Not_In_Transaction, model.Key())
	}

	query := db.NewQuery()
	query.Table(model.Table()).Columns(model.Columns()...).For().Update()
	call(query)
	return db.QueryRowBy(ctx, conn.Get(model.Key()), query, model)
}

func Table(ctx context.Context, table string, call func(table ksql.TableInterface)) error {
	conn, err := defaultSharding()
	if err != nil {
		return err
	}
	return conn.Range(func(index int, c ksql.ConnectionInterface) error {
		name := fmt.Sprintf("%s_%d", table, index)
		ta := db.NewTable().Table(name).WithConn(c).Create().IfNotExists()
		call(ta)
		if err := ta.Exec(ctx); err != nil {
			return fmt.Errorf("alter table: %s error: %s", name, err)
		}

		return nil
	})
}

func Schema(ctx context.Context, schema string, call func(schema ksql.SchemaInterface)) error {
	conn, err := defaultSharding()
	if err != nil {
		return err
	}
	return conn.Range(func(index int, c ksql.ConnectionInterface) error {
		sc := db.NewSchema().Schema(schema).IfNotExists()
		call(sc)
		_, err := db.ExecBy(ctx, c, sc)
		return err
	})
}

func DropTable(ctx context.Context, table string) error {
	conn, err := defaultSharding()
	if err != nil {
		return err
	}
	return conn.Range(func(index int, c ksql.ConnectionInterface) error {
		return db.DropTableIfExistsBy(ctx, c, fmt.Sprintf("%s_%d", table, index))
	})
}

func ShowDDL(ctx context.Context, table string) (string, error) {
	conn, err := defaultSharding()
	if err != nil {
		return "", err
	}
	first := conn.first()
	if first == nil {
		return "", db.Err_Database_Not_Initialized
	}
	return db.ShowDDLBy(ctx, first, table)
}
