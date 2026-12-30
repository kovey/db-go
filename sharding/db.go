package sharding

import (
	"context"
	"database/sql"
	"errors"
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/db"
)

var database *Connection

func Init(configs []db.Config) error {
	if len(configs) == 0 {
		return errors.New("sharding configs is empty")
	}
	conn := &Connection{baseConnection: &baseConnection{conns: make([]ksql.ConnectionInterface, 0, len(configs))}, currents: make(map[any]ksql.ConnectionInterface)}
	for _, conf := range configs {
		dbConn, err := sql.Open(conf.DriverName, conf.DataSourceName)
		if err != nil {
			_ = conn.Close()
			return err
		}

		dbConn.SetConnMaxIdleTime(conf.MaxIdleTime)
		dbConn.SetConnMaxLifetime(conf.MaxLifeTime)
		dbConn.SetMaxIdleConns(conf.MaxIdleConns)
		dbConn.SetMaxOpenConns(conf.MaxOpenConns)
		c, err := db.Open(dbConn, conf.DriverName)
		if err != nil {
			_ = dbConn.Close()
			_ = conn.Close()
			return err
		}

		conn.conns = append(conn.conns, c)
		conn.driverName = conf.DriverName
	}

	conn.count = len(conn.conns)
	database = conn
	return nil
}

func InitBy(driverName string, conns []*sql.DB) error {
	if len(conns) == 0 {
		return errors.New("sharding conns is empty")
	}
	conn := &Connection{baseConnection: &baseConnection{conns: make([]ksql.ConnectionInterface, len(conns)), driverName: driverName}, currents: make(map[any]ksql.ConnectionInterface)}
	for index, co := range conns {
		c, err := db.Open(co, driverName)
		if err != nil {
			return err
		}

		conn.conns[index] = c
	}

	conn.count = len(conn.conns)
	database = conn
	return nil
}

func Database(key any) *sql.DB {
	if database == nil {
		return nil
	}
	return database.Database(key)
}

func Get() ConnectionInterface {
	if database == nil {
		return nil
	}
	return database.Clone()
}

func Close() error {
	if database == nil {
		return nil
	}

	return database.Close()
}

func defaultSharding() (*Connection, error) {
	if database == nil {
		return nil, db.Err_Database_Not_Initialized
	}
	return database, nil
}

func Insert(key any, ctx context.Context, table string, data *db.Data) (int64, error) {
	if database == nil {
		return 0, db.Err_Database_Not_Initialized
	}
	return InsertBy(key, ctx, database, table, data)
}

func Update(key any, ctx context.Context, table string, data *db.Data, where ksql.WhereInterface) (int64, error) {
	if database == nil {
		return 0, db.Err_Database_Not_Initialized
	}
	return UpdateBy(key, ctx, database, table, data, where)
}

func Delete(key any, ctx context.Context, table string, where ksql.WhereInterface) (int64, error) {
	if database == nil {
		return 0, db.Err_Database_Not_Initialized
	}
	return DeleteBy(key, ctx, database, table, where)
}

func Exec(key any, ctx context.Context, op ksql.SqlInterface) (int64, error) {
	if database == nil {
		return 0, db.Err_Database_Not_Initialized
	}
	return ExecBy(key, ctx, database, op)
}

func InsertBy(key any, ctx context.Context, conn ConnectionInterface, table string, data *db.Data) (int64, error) {
	if conn == nil {
		return 0, db.Err_Database_Not_Initialized
	}
	return db.InsertBy(ctx, conn.Get(key), table, data)
}

func UpdateBy(key any, ctx context.Context, conn ConnectionInterface, table string, data *db.Data, where ksql.WhereInterface) (int64, error) {
	if conn == nil {
		return 0, db.Err_Database_Not_Initialized
	}
	return db.UpdateBy(ctx, conn.Get(key), table, data, where)
}

func DeleteBy(key any, ctx context.Context, conn ConnectionInterface, table string, where ksql.WhereInterface) (int64, error) {
	if conn == nil {
		return 0, db.Err_Database_Not_Initialized
	}
	return db.DeleteBy(ctx, conn.Get(key), table, where)
}

func ExecBy(key any, ctx context.Context, conn ConnectionInterface, op ksql.SqlInterface) (int64, error) {
	if conn == nil {
		return 0, db.Err_Database_Not_Initialized
	}
	return db.ExecBy(ctx, conn.Get(key), op)
}

func Query[T ksql.RowInterface](key any, ctx context.Context, op ksql.QueryInterface, models *[]T) error {
	if database == nil {
		return db.Err_Database_Not_Initialized
	}
	return QueryBy(key, ctx, database, op, models)
}

func QueryBy[T ksql.RowInterface](key any, ctx context.Context, conn ConnectionInterface, op ksql.QueryInterface, models *[]T) error {
	if conn == nil {
		return db.Err_Database_Not_Initialized
	}
	if err := db.QueryBy(ctx, conn.Get(key), op, models); err != nil {
		return err
	}

	for _, model := range *models {
		var tmp any = model
		if t, ok := tmp.(ShardingInterface); ok {
			t.WithKey(key)
		}
	}

	return nil
}

func QueryRow[T ksql.RowInterface](key any, ctx context.Context, op ksql.QueryInterface, model T) error {
	if database == nil {
		return db.Err_Database_Not_Initialized
	}
	return QueryRowBy(key, ctx, database, op, model)
}

func QueryRowBy[T ksql.RowInterface](key any, ctx context.Context, conn ConnectionInterface, op ksql.QueryInterface, model T) error {
	if conn == nil {
		return db.Err_Database_Not_Initialized
	}
	var tmp any = model
	if t, ok := tmp.(ShardingInterface); ok {
		t.WithKey(key)
	}

	return db.QueryRowBy(ctx, conn.Get(key), op, model)
}

func Find[T db.FindType](ctx context.Context, model ModelInterface, id T) error {
	if database == nil {
		return db.Err_Database_Not_Initialized
	}
	return FindWith(ctx, database, model, id)
}

func FindWith[T db.FindType](ctx context.Context, conn ConnectionInterface, model ModelInterface, id T) error {
	if conn == nil {
		return db.Err_Database_Not_Initialized
	}
	query := db.NewQuery()
	query.Table(model.Table()).Columns(model.Columns()...).Where(model.PrimaryId(), "=", id)
	return db.QueryRowBy(ctx, conn.Get(model.Key()), query, model)
}

func FindBy(ctx context.Context, model ModelInterface, call func(query ksql.QueryInterface)) error {
	if database == nil {
		return db.Err_Database_Not_Initialized
	}
	return FindByWith(ctx, database, model, call)
}
