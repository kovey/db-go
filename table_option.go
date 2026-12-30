package ksql

type RowFormat string

const (
	Row_Format_Default RowFormat = "DEFAULT"
)

const (
	Row_Format_Dynamic RowFormat = "DYNAMIC"
)

const (
	Row_Format_Fixed RowFormat = "FIXED"
)

const (
	Row_Format_Compressed RowFormat = "COMPRESSED"
)

const (
	Row_Format_Redundant RowFormat = "REDUNDANT"
)

const (
	Row_Format_Compact RowFormat = "COMPACT"
)

type InsertMethod string

const (
	Insert_Method_No InsertMethod = "NO"
)

const (
	Insert_Method_Last InsertMethod = "LAST"
)

const (
	Insert_Method_First InsertMethod = "FIRST"
)

type TableOptVal string

const (
	Table_Opt_Val_0 TableOptVal = "0"
)

const (
	Table_Opt_Val_1 TableOptVal = "1"
)

const (
	Table_Opt_Val_Default TableOptVal = "DEFAULT"
)

const (
	Table_Opt_Val_Y TableOptVal = "Y"
)

const (
	Table_Opt_Val_N TableOptVal = "N"
)

const (
	Table_Opt_Val_ZLIB TableOptVal = "ZLIB"
)

const (
	Table_Opt_Val_LZ4 TableOptVal = "LZ4"
)

const (
	Table_Opt_Val_NONE TableOptVal = "NONE"
)
