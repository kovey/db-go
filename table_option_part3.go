package ksql

const (
	Table_Opt_Key_Password TableOptKey = "PASSWORD"
)

const (
	Table_Opt_Key_Secondary_Engine_Attribute TableOptKey = "SECONDARY_ENGINE_ATTRIBUTE"
)

const (
	Table_Opt_Key_Stats_Auto_Recalc TableOptKey = "STATS_AUTO_RECALC"
)

const (
	Table_Opt_Key_Stats_Persistent TableOptKey = "STATS_PERSISTENT"
)

const (
	Table_Opt_Key_Stats_Sample_Pages TableOptKey = "STATS_SAMPLE_PAGES"
)

func (t TableOptKey) IsStr() bool {
	switch t {
	case Table_Opt_Key_Comment, Table_Opt_Key_Compression, Table_Opt_Key_Connection, Table_Opt_Key_Directory, Table_Opt_Key_Encryption,
		Table_Opt_Key_Engine_Attribute, Table_Opt_Key_Password, Table_Opt_Key_Secondary_Engine_Attribute:
		return true
	default:
		return false
	}
}

type TableOptPrefix string

const (
	Table_Opt_Prefix_Default TableOptPrefix = "DEFAULT"
)

const (
	Table_Opt_Prefix_Data TableOptPrefix = "DATA"
)

const (
	Table_Opt_Prefix_Index TableOptPrefix = "INDEX"
)

type PartitionDefinitionOptKey string

const (
	Partition_Definition_Opt_Key_Engine = "STORAGE ENGINE"
)

const (
	Partition_Definition_Opt_Key_Comment = "COMMENT"
)

const (
	Partition_Definition_Opt_Key_Data_Directory = "DATA DIRECTORY"
)

const (
	Partition_Definition_Opt_Key_Index_Directory = "INDEX DIRECTORY"
)

const (
	Partition_Definition_Opt_Key_Max_Rows = "MAX_ROWS"
)

const (
	Partition_Definition_Opt_Key_Min_Rows = "MIN_ROWS"
)

const (
	Partition_Definition_Opt_Key_Tablespace = "TABLESPACE"
)

func (t PartitionDefinitionOptKey) IsStr() bool {
	switch t {
	case Partition_Definition_Opt_Key_Comment, Partition_Definition_Opt_Key_Data_Directory, Partition_Definition_Opt_Key_Index_Directory:
		return true
	default:
		return false
	}
}
