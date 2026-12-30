package db

import (
	"context"
	"database/sql"
	"errors"
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/logger"
	"sync"
	"sync/atomic"
	"time"
)

var Err_Un_Support_Operate = errors.New("unsupport operate")

var Err_Not_In_Transaction = errors.New("not in transaction")

var Err_Database_Not_Initialized = errors.New("database not initialized")

var Err_Un_Support_Save_Point = errors.New("unsupport save point")

var Err_Model_Type_Mismatch = errors.New("model clone type mismatch")

var (
	dbMu     sync.RWMutex
	database ksql.ConnectionInterface
	logOpen  atomic.Bool
)

type Config struct {
	DriverName     string
	DataSourceName string
	MaxIdleTime    time.Duration
	MaxLifeTime    time.Duration
	MaxIdleConns   int
	MaxOpenConns   int
	LogOpened      bool
	LogMax         int
}

func defaultConn() (ksql.ConnectionInterface, error) {
	dbMu.RLock()
	conn := database
	dbMu.RUnlock()
	if conn == nil {
		return nil, Err_Database_Not_Initialized
	}
	return conn, nil
}

func Database() *sql.DB {
	conn, err := defaultConn()
	if err != nil {
		return nil
	}
	return conn.Database()
}

func Open(conn *sql.DB, driverName string) (ksql.ConnectionInterface, error) {
	if conn == nil {
		return nil, errors.New("sql db is nil")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.PingContext(ctx); err != nil {
		return nil, err
	}

	return &Connection{database: conn, driverName: driverName}, nil
}

func Get() (ksql.ConnectionInterface, error) {
	conn, err := defaultConn()
	if err != nil {
		return nil, err
	}
	return conn.Clone(), nil
}

func InitBy(db *sql.DB, driverName string) error {
	conn, err := Open(db, driverName)
	if err != nil {
		return err
	}

	dbMu.Lock()
	database = conn
	dbMu.Unlock()
	return nil
}

// init global connection
func Init(conf Config) error {
	db, err := sql.Open(conf.DriverName, conf.DataSourceName)
	if err != nil {
		return err
	}

	db.SetConnMaxIdleTime(conf.MaxIdleTime)
	db.SetConnMaxLifetime(conf.MaxLifeTime)
	db.SetMaxIdleConns(conf.MaxIdleConns)
	db.SetMaxOpenConns(conf.MaxOpenConns)
	conn, err := Open(db, conf.DriverName)
	if err != nil {
		_ = db.Close()
		return err
	}

	logOpen.Store(conf.LogOpened)
	dbMu.Lock()
	old := database
	database = conn
	dbMu.Unlock()
	if old != nil && old.Database() != nil {
		_ = old.Database().Close()
	}
	if conf.LogOpened {
		logger.Open(conf.LogMax)
	}
	return nil
}

func Close() error {
	if logOpen.Swap(false) {
		logger.Close()
	}
	dbMu.Lock()
	conn := database
	database = nil
	dbMu.Unlock()
	if conn == nil || conn.Database() == nil {
		return nil
	}

	return conn.Database().Close()
}

func LogUseFile(path string) {
	logger.UseFile(path)
}

func InsertBy(ctx context.Context, conn ksql.ConnectionInterface, table string, data *Data) (int64, error) {
	if conn == nil {
		return 0, Err_Database_Not_Initialized
	}
	op := NewInsert()
	op.Table(table)
	data.Range(func(key string, val any) {
		op.Add(key, val)
	})

	return conn.Insert(ctx, op)
}

func Insert(ctx context.Context, table string, data *Data) (int64, error) {
	conn, err := defaultConn()
	if err != nil {
		return 0, err
	}
	return InsertBy(ctx, conn, table, data)
}

func InsertFromBy(ctx context.Context, conn ksql.ConnectionInterface, table string, columns []string, query ksql.QueryInterface) (int64, error) {
	if conn == nil {
		return 0, Err_Database_Not_Initialized
	}
	op := NewInsert()
	op.Table(table).Columns(columns...).From(query)
	return conn.Insert(ctx, op)
}

func InsertFrom(ctx context.Context, table string, columns []string, query ksql.QueryInterface) (int64, error) {
	conn, err := defaultConn()
	if err != nil {
		return 0, err
	}
	return InsertFromBy(ctx, conn, table, columns, query)
}

func UpdateBy(ctx context.Context, conn ksql.ConnectionInterface, table string, data *Data, where ksql.WhereInterface) (int64, error) {
	if conn == nil {
		return 0, Err_Database_Not_Initialized
	}
	op := NewUpdate()
	op.Table(table)
	data.Range(func(key string, val any) {
		op.Set(key, val)
	})
	op.Where(where)

	return conn.Exec(ctx, op)
}

func Update(ctx context.Context, table string, data *Data, where ksql.WhereInterface) (int64, error) {
	conn, err := defaultConn()
	if err != nil {
		return 0, err
	}
	return UpdateBy(ctx, conn, table, data, where)
}

func DeleteBy(ctx context.Context, conn ksql.ConnectionInterface, table string, where ksql.WhereInterface) (int64, error) {
	if conn == nil {
		return 0, Err_Database_Not_Initialized
	}
	op := NewDelete()
	op.Table(table).Where(where)

	return conn.Exec(ctx, op)
}
