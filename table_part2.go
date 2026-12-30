package ksql

type ChangeColumnInterface interface {
	BuildInterface
	Old(column string) ChangeColumnInterface
	New(column, t string, length, scale int, sets ...string) ColumnInterface
	First() ChangeColumnInterface
	After(column string) ChangeColumnInterface
}

type ModifyColumnInterface interface {
	BuildInterface
	Column(t string, length, scale int, sets ...string) ColumnInterface
	First() ModifyColumnInterface
	After(column string) ModifyColumnInterface
}

type TableAddColumnInterface interface {
	BuildInterface
	Column(column, t string, length, scale int, sets ...string) ColumnInterface
	First() TableAddColumnInterface
	After(column string) TableAddColumnInterface
}

type TableMultiAddColumnInterface interface {
	BuildInterface
	Column(column, t string, length, scale int, sets ...string) ColumnInterface
	First() TableAddColumnInterface
	After(column string) TableAddColumnInterface
}

type RenameColumnInterface interface {
	BuildInterface
	Old(column string) RenameColumnInterface
	New(column string) RenameColumnInterface
}

type RenameIndexInterface interface {
	BuildInterface
	Old(index string) RenameIndexInterface
	New(index string) RenameIndexInterface
	Type(typ IndexSubType) RenameIndexInterface
}

type TablespaceInterface interface {
	SqlInterface
	Tablespace(tablespace string) TablespaceInterface
	Option(key, value string) TablespaceInterface
	OptionStr(key, value string) TablespaceInterface
	OptionWith(prefix, key, value string) TablespaceInterface
	OptionStrWith(prefix, key, value string) TablespaceInterface
	OptionOnlyKey(key string) TablespaceInterface
	Alter() TablespaceInterface
	Undo() TablespaceInterface
}

type TriggerOrderType string

const (
	Trigger_Order_Type_Follows TriggerOrderType = "FOLLOWS"
)

const (
	Trigger_Order_Type_Precedes TriggerOrderType = "PRECEDES"
)

type TriggerInterface interface {
	SqlInterface
	Trigger(trigger string) TriggerInterface
	Definer(definer string) TriggerInterface
	IfNotExists() TriggerInterface
	Before() TriggerInterface
	After() TriggerInterface
	Insert() TriggerInterface
	Update() TriggerInterface
	Delete() TriggerInterface
	On(table string) TriggerInterface
	Order(typ TriggerOrderType, otherTrigger string) TriggerInterface
	Body(sql SqlInterface) TriggerInterface
	BodyRaw(sql ExpressInterface) TriggerInterface
}

type ViewAlg string

const (
	View_Alg_Undefined ViewAlg = "UNDEFINED"
)

const (
	View_Alg_Merge ViewAlg = "MERGE"
)

const (
	View_Alg_Tempable ViewAlg = "TEMPTABLE"
)

type ViewInterface interface {
	SqlInterface
	Replace() ViewInterface
	Algorithm(alg ViewAlg) ViewInterface
	Definer(definer string) ViewInterface
	SqlSecurity(security SqlSecurity) ViewInterface
	View(name string) ViewInterface
	Columns(columns ...string) ViewInterface
	As(query QueryInterface) ViewInterface
	WithCascaded() ViewInterface
	WithLocal() ViewInterface
	CheckOption() ViewInterface
	Alter() ViewInterface
}
