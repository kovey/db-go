package ksql

import (
	"context"
	"database/sql"
)

type TxError interface {
	error
	Begin() error
	Call() error
	Rollback() error
	Commit() error
}

type ConnectionInterface interface {
	Exec(ctx context.Context, op SqlInterface) (int64, error)
	QueryRow(ctx context.Context, op QueryInterface, model RowInterface) error
	Insert(ctx context.Context, op InsertInterface) (int64, error)
	Update(ctx context.Context, op UpdateInterface) (int64, error)
	Delete(ctx context.Context, op DeleteInterface) (int64, error)
	Database() *sql.DB
	Prepare(ctx context.Context, op SqlInterface) (*sql.Stmt, error)
	ExecRaw(ctx context.Context, raw ExpressInterface) (sql.Result, error)
	PrepareRaw(ctx context.Context, raw ExpressInterface) (*sql.Stmt, error)
	QueryRowRaw(ctx context.Context, raw ExpressInterface, model RowInterface) error
	DriverName() string
	InTransaction() bool
	Clone() ConnectionInterface
	Begin(ctx context.Context, options *sql.TxOptions) error
	Rollback(ctx context.Context) error
	Commit(ctx context.Context) error
	Transaction(ctx context.Context, call func(ctx context.Context, conn ConnectionInterface) error) TxError
	TransactionBy(ctx context.Context, options *sql.TxOptions, call func(ctx context.Context, conn ConnectionInterface) error) TxError
	BeginTo(ctx context.Context, point string) error
	RollbackTo(ctx context.Context, point string) error
	CommitTo(ctx context.Context, point string) error
	ScanRaw(ctx context.Context, raw ExpressInterface, data ...any) error
	Scan(ctx context.Context, query QueryInterface, data ...any) error
}

type ExpressInterface interface {
	Statement() string
	Binds() []any
	IsExec() bool
	Type() SqlType
}

type RowInterface interface {
	Values() []any
	Clone() RowInterface
	WithConn(ConnectionInterface)
	Scan(s ScanInterface, r RowInterface) error
	Conn() ConnectionInterface
	Sharding(Sharding)
}

type ModelInterface interface {
	RowInterface
	Table() string
	Columns() []string
	PrimaryId() string
	Save(ctx context.Context) error
	Delete(ctx context.Context) error
	OnUpdateBefore(conn ConnectionInterface) error
	OnUpdateAfter(conn ConnectionInterface) error
	OnCreateBefore(conn ConnectionInterface) error
	OnCreateAfter(conn ConnectionInterface) error
	OnDeleteBefore(conn ConnectionInterface) error
	OnDeleteAfter(conn ConnectionInterface) error
	Empty() bool
}

type SqlInterface interface {
	Prepare() string
	Binds() []any
}

type WhereInterface interface {
	BuildInterface
	Where(column string, op Op, data any) WhereInterface
	In(column string, data []any) WhereInterface
	NotIn(column string, data []any) WhereInterface
	IsNull(column string) WhereInterface
	IsNotNull(column string) WhereInterface
	Express(raw ExpressInterface) WhereInterface
	OrWhere(call func(o WhereInterface)) WhereInterface
	InBy(column string, sub QueryInterface) WhereInterface
	NotInBy(column string, sub QueryInterface) WhereInterface
	Between(column string, begin, end any) WhereInterface
	NotBetween(column string, begin, end any) WhereInterface
	AndWhere(call func(o WhereInterface)) WhereInterface
	Empty() bool
	Binds() []any
	Clone() WhereInterface
}

type HavingInterface interface {
	BuildInterface
	Having(column string, op Op, data any) HavingInterface
	In(column string, data []any) HavingInterface
	NotIn(column string, data []any) HavingInterface
	IsNull(column string) HavingInterface
	IsNotNull(column string) HavingInterface
	Express(raw ExpressInterface) HavingInterface
	OrHaving(call func(o HavingInterface)) HavingInterface
	InBy(column string, sub QueryInterface) HavingInterface
	NotInBy(column string, sub QueryInterface) HavingInterface
	Between(column string, begin, end any) HavingInterface
	NotBetween(column string, begin, end any) HavingInterface
	AndHaving(call func(o HavingInterface)) HavingInterface
	Empty() bool
	Binds() []any
	Clone() HavingInterface
}

type JoinInterface interface {
	BuildInterface
	Table(table string) JoinInterface
	As(as string) JoinInterface
	On(column, op, val string) JoinInterface
	OnOr(call func(JoinOnInterface)) JoinInterface
	Express(express ExpressInterface) JoinInterface
	Left() JoinInterface
	Right() JoinInterface
	Inner() JoinInterface
	Binds() []any
}

type JoinOnInterface interface {
	BuildInterface
	On(column, op, val string) JoinOnInterface
	OnVal(column, op string, val any) JoinOnInterface
}

type InsertInterface interface {
	SqlInterface
	Add(column string, data any) InsertInterface
	Table(table string) InsertInterface
	From(query QueryInterface) InsertInterface
	FromTable(table string) InsertInterface
	Columns(columns ...string) InsertInterface
	Values(datas ...any) InsertInterface
	Set(column, value string) InsertInterface
	SetColumn(column, otherColumn string) InsertInterface
	SetExpress(expr ExpressInterface) InsertInterface
	LowPriority() InsertInterface
	Delayed() InsertInterface
	HighPriority() InsertInterface
	Ignore() InsertInterface
	Partitions(names ...string) InsertInterface
	As(rowAlias string, colAlias ...string) InsertInterface
	OnDuplicateKeyUpdate(column, value string) InsertInterface
	OnDuplicateKeyUpdateColumn(column, otherColumn string) InsertInterface
	OnDuplicateKeyUpdateExpress(expr ExpressInterface) InsertInterface
}

type UpdateInterface interface {
	SqlInterface
	Set(column string, data any) UpdateInterface
	Where(WhereInterface) UpdateInterface
	Table(table string) UpdateInterface
	LowPriority() UpdateInterface
	Ignore() UpdateInterface
	OrderByAsc(columns ...string) UpdateInterface
	OrderByDesc(columns ...string) UpdateInterface
	SetExpress(expre ExpressInterface) UpdateInterface
	SetColumn(column string, otherColumn string) UpdateInterface
	Limit(limit int) UpdateInterface
	IncColumn(column string, data int) UpdateInterface
}

type UpdateMultiInterface interface {
	SqlInterface
	Set(column string, data any) UpdateMultiInterface
	Where(WhereInterface) UpdateMultiInterface
	Table(table string) UpdateMultiInterface
	SetExpress(expre ExpressInterface) UpdateMultiInterface
	SetColumn(column string, otherColumn string) UpdateMultiInterface
	LowPriority() UpdateMultiInterface
	Ignore() UpdateMultiInterface
	Join(table string) JoinInterface
	JoinExpress(express ExpressInterface) JoinInterface
	LeftJoin(table string) JoinInterface
	RightJoin(table string) JoinInterface
}

type ColumnFormat string

const (
	Column_Format_Fixed ColumnFormat = "FIXED"
)

const (
	Column_Format_Dynamic ColumnFormat = "DYNAMIC"
)

const (
	Column_Format_Default ColumnFormat = "DEFAULT"
)

type ColumnStorage string

const (
	Column_Storage_Disk ColumnStorage = "DISK"
)

const (
	Column_Storage_Memory ColumnStorage = "MEMORY"
)
