package ksql

type IndexType byte

const (
	Index_Type_Normal IndexType = 0x1
)

const (
	Index_Type_Unique IndexType = 0x2
)

const (
	Index_Type_Primary IndexType = 0x3
)

const (
	Index_Type_FullText IndexType = 0x4
)

const (
	Index_Type_Spatial IndexType = 0x5
)

const (
	Index_Type_Foreign IndexType = 0x6
)

func (i IndexType) String() string {
	switch i {
	case Index_Type_FullText:
		return "FULLTEXT"
	case Index_Type_Spatial:
		return "SPATIAL"
	case Index_Type_Unique:
		return "UNIQUE"
	default:
		return ""
	}
}

type IndexSubType string

const (
	Index_Sub_Type_Key IndexSubType = "KEY"
)

const (
	Index_Sub_Type_Index IndexSubType = "INDEX"
)

type IndexAlg string

const (
	Index_Alg_BTree IndexAlg = "BTREE"
)

const (
	Index_Alg_Hash IndexAlg = "HASH"
)

type IndexAlgOption string

const (
	Index_Alg_Option_Default IndexAlgOption = "DEFAULT"
)

const (
	Index_Alg_Option_Inplace IndexAlgOption = "INPLACE"
)

const (
	Index_Alg_Option_Copy IndexAlgOption = "COPY"
)

// DEFAULT | NONE | SHARED | EXCLUSIVE
type IndexLockOption string

const (
	Index_Lock_Option_Default IndexLockOption = "DEFAULT"
)
