package ksql

type DeleteMultiInterface interface {
	SqlInterface
	LowPriority() DeleteMultiInterface
	Quick() DeleteMultiInterface
	Ignore() DeleteMultiInterface
	Table(table string) DeleteMultiInterface
	TableAs(table, as string) DeleteMultiInterface
	Join(table string) JoinInterface
	JoinExpress(express ExpressInterface) JoinInterface
	LeftJoin(table string) JoinInterface
	RightJoin(table string) JoinInterface
	Where(WhereInterface) DeleteMultiInterface
}

type ForInterface interface {
	BuildInterface
	Update() ForInterface
	Share() ForInterface
	Of(tables ...string) ForInterface
	NoWait() ForInterface
	SkipLocked() ForInterface
	LockInShareMode() ForInterface
}

type QueryInterface interface {
	SqlInterface
	Sharding(sharding Sharding)
	GetSharding() Sharding
	Table(table string) QueryInterface
	TableBy(query QueryInterface, as string) QueryInterface
	As(as string) QueryInterface
	Column(column, as string) QueryInterface
	Func(fun, column, as string) QueryInterface
	Columns(columns ...string) QueryInterface
	ColumnsExpress(expresses ...ExpressInterface) QueryInterface
	Where(column string, op Op, val any) QueryInterface
	WhereExpress(expresses ...ExpressInterface) QueryInterface
	OrWhere(callback func(WhereInterface)) QueryInterface
	WhereIsNull(column string) QueryInterface
	WhereIsNotNull(column string) QueryInterface
	WhereIn(column string, data []any) QueryInterface
	WhereNotIn(column string, data []any) QueryInterface
	WhereInBy(column string, query QueryInterface) QueryInterface
	WhereNotInBy(column string, query QueryInterface) QueryInterface
	AndWhere(call func(w WhereInterface)) QueryInterface
	Between(column string, begin, end any) QueryInterface
	NotBetween(column string, begin, end any) QueryInterface
	Having(column string, op Op, val any) QueryInterface
	HavingExpress(expresses ...ExpressInterface) QueryInterface
	OrHaving(callback func(HavingInterface)) QueryInterface
	HavingIsNull(column string) QueryInterface
	HavingIsNotNull(column string) QueryInterface
	HavingIn(column string, data []any) QueryInterface
	HavingNotIn(column string, data []any) QueryInterface
	HavingInBy(column string, query QueryInterface) QueryInterface
	HavingNotInBy(column string, query QueryInterface) QueryInterface
	HavingBetween(column string, begin, end any) QueryInterface
	HavingNotBetween(column string, begin, end any) QueryInterface
	AndHaving(call func(h HavingInterface)) QueryInterface
	Limit(limit int) QueryInterface
	Offset(offset int) QueryInterface
	Order(column ...string) QueryInterface
	OrderDesc(column ...string) QueryInterface
	Group(column ...string) QueryInterface
	Join(table string) JoinInterface
	JoinExpress(express ExpressInterface) JoinInterface
	LeftJoin(table string) JoinInterface
	RightJoin(table string) JoinInterface
	Clone() QueryInterface
	Pagination(page, pageSize int) QueryInterface
	Distinct() QueryInterface
	FuncDistinct(fun, column, as string) QueryInterface
	IntoVar(vars ...string) QueryInterface
	All() QueryInterface
	DistinctRow() QueryInterface
	HighPriority() QueryInterface
	StraightJoin() QueryInterface
	SqlSmallResult() QueryInterface
	SqlBigResult() QueryInterface
	SqlBufferResult() QueryInterface
	SqlNoCache() QueryInterface
	SqlCalcFoundRows() QueryInterface
	Partitions(names ...string) QueryInterface
	GroupWithRollUp() QueryInterface
	Window(window, as string) QueryInterface
	OrderWithRollUp() QueryInterface
	For() ForInterface
	WhereInCall(column string, call func(query QueryInterface)) QueryInterface
	WhereNotInCall(column string, call func(query QueryInterface)) QueryInterface
	ClearColumns() QueryInterface
	ClearOrder() QueryInterface
	ClearLimit() QueryInterface
	ClearFor() QueryInterface
	ClearGroup() QueryInterface
	ClearHaving() QueryInterface
	HasGroup() bool
	IsDistinct() bool
}

type CreateTableInterface interface {
	SqlInterface
	AddColumnInterface
	AddIndex(name string) TableIndexInterface
	Table(table string) CreateTableInterface
	Engine(engine string) CreateTableInterface
	Charset(charset string) CreateTableInterface
	Collate(collate string) CreateTableInterface
	Comment(comment string) CreateTableInterface
	AddPrimary(column string) TableIndexInterface
	AddUnique(name string, columns ...string) TableIndexInterface
	As(QueryInterface) CreateTableInterface
	Like(table string) CreateTableInterface
	Temporary() CreateTableInterface
	Options() TableOptionsInterface
	PartitionOptions() PartitionOptionsInterface
	IfNotExists() CreateTableInterface
}

type DropTableInterface interface {
	SqlInterface
	Table(table string) DropTableInterface
	IfExists() DropTableInterface
	Temporary() DropTableInterface
	Restrict() DropTableInterface
	Cascade() DropTableInterface
}

type DropTablespaceInterface interface {
	SqlInterface
	Tablespace(table string) DropTablespaceInterface
	Undo() DropTablespaceInterface
	Engine(engine string) DropTablespaceInterface
}

type DropTriggerInterface interface {
	SqlInterface
	Trigger(trigger string) DropTriggerInterface
	IfExists() DropTriggerInterface
	Schema(schema string) DropTriggerInterface
}

type DropViewInterface interface {
	SqlInterface
	View(view string) DropViewInterface
	IfExists() DropViewInterface
	Restrict() DropViewInterface
	Cascade() DropViewInterface
}

type RenameTableInterface interface {
	SqlInterface
	Table(from, to string) RenameTableInterface
}

type TruncateTableInterface interface {
	SqlInterface
	Table(table string) TruncateTableInterface
}

type DropSchemaInterface interface {
	SqlInterface
	Schema(schema string) DropSchemaInterface
	IfExists() DropSchemaInterface
}

type DropEventInterface interface {
	SqlInterface
	Event(event string) DropEventInterface
	IfExists() DropEventInterface
}

type DropFunctionInterface interface {
	SqlInterface
	Function(function string) DropFunctionInterface
	IfExists() DropFunctionInterface
}

type DropProcedureInterface interface {
	SqlInterface
	Procedure(procedure string) DropProcedureInterface
	IfExists() DropProcedureInterface
}

type DropIndexInterface interface {
	SqlInterface
	Index(index string) DropIndexInterface
	Table(table string) DropIndexInterface
	Algorithm(alg IndexAlgOption) DropIndexInterface
	Lock(lock IndexLockOption) DropIndexInterface
}

type DropLogFileGroupInterface interface {
	SqlInterface
	LogFileGroup(logFileGroup string) DropLogFileGroupInterface
	Engine(engine string) DropLogFileGroupInterface
}

type DropServerInterface interface {
	SqlInterface
	Server(server string) DropServerInterface
	IfExists() DropServerInterface
}

type DropSpatialReferenceSystemInterface interface {
	SqlInterface
	Srid(srid string) DropSpatialReferenceSystemInterface
	IfExists() DropSpatialReferenceSystemInterface
}

type SchemaInterface interface {
	SqlInterface
	Create() SchemaInterface
	Alter() SchemaInterface
	Schema(schema string) SchemaInterface
	Charset(charset string) SchemaInterface
	Collate(collate string) SchemaInterface
	Encryption(encryption string) SchemaInterface
	ReadOnly(readOnly string) SchemaInterface
	IfNotExists() SchemaInterface
}

type PaginationInterface[T RowInterface] interface {
	List() []T
	TotalPage() uint64
	TotalCount() uint64
	Set(totalCount, pageSize uint64)
}
