package ksql

const (
	Index_Lock_Option_None IndexLockOption = "NONE"
)

const (
	Index_Lock_Option_Shared IndexLockOption = "SHARED"
)

const (
	Index_Lock_Option_Exclusive IndexLockOption = "EXCLUSIVE"
)

type SqlType string

const (
	Sql_Type_Insert SqlType = "INSERT"
)

const (
	Sql_Type_Update SqlType = "UPDATE"
)

const (
	Sql_Type_Delete SqlType = "DELETE"
)

const (
	Sql_Type_Drop SqlType = "DROP"
)

const (
	Sql_Type_Alter SqlType = "ALTER"
)

const (
	Sql_Type_Create SqlType = "CREATE"
)

const (
	Sql_Type_Query SqlType = "QUERY"
)

const (
	Sql_Type_Save_Point SqlType = "SAVEPOINT"
)

const (
	Sql_Type_Release SqlType = "RELEASE"
)

const (
	Sql_Type_Rollback SqlType = "ROLLBACK"
)

const (
	Sql_Type_Replace SqlType = "REPLACE"
)

const (
	Sql_Type_Truncate SqlType = "TRUNCATE"
)

const (
	Sql_Type_Set SqlType = "SET"
)

const (
	Sql_Type_Call SqlType = "CALL"
)

const (
	Sql_Type_Other SqlType = "OTHER"
)

type Op string
