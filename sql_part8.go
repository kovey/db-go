package ksql

func (i IntervalUnit) IsNumber() bool {
	switch i {
	case Interval_Year, Interval_Quarter, Interval_Month, Interval_Day, Interval_Hour, Interval_Minute, Interval_Week, Interval_Second:
		return true
	default:
		return false
	}
}

type EventStatus string

const (
	Event_Status_Enable EventStatus = "ENABLE"
)

const (
	Event_Status_Disable EventStatus = "DISABLE"
)

const (
	Event_Status_Disable_On_Slave EventStatus = "DISABLE ON SLAVE"
)

type EventInterface interface {
	SqlInterface
	Definer(name string) EventInterface
	IfNotExists() EventInterface
	Event(name string) EventInterface
	Comment(comment string) EventInterface
	Do(sql SqlInterface) EventInterface
	DoRaw(sql ExpressInterface) EventInterface
	At(timestamp string) EventInterface
	AtInterval(interval string, unit IntervalUnit) EventInterface
	Every(interval string, unit IntervalUnit) EventInterface
	Starts(timestamp string) EventInterface
	StartsInterval(interval string, unit IntervalUnit) EventInterface
	Ends(timestamp string) EventInterface
	EndsInterval(interval string, unit IntervalUnit) EventInterface
	Status(status EventStatus) EventInterface
	OnCompletion() EventInterface
	OnCompletionNot() EventInterface
	Rename(name string) EventInterface
	Alter() EventInterface
}

type ProcedureSqlType string

const (
	Procedure_Sql_Type_Contains_Sql ProcedureSqlType = "CONTAINS SQL"
)

const (
	Procedure_Sql_Type_No_Sql ProcedureSqlType = "NO SQL"
)

const (
	Procedure_Sql_Type_Redis_Sql_Data ProcedureSqlType = "READS SQL DATA"
)

const (
	Procedure_Sql_Type_Modifies_Sql_Data ProcedureSqlType = "MODIFIES SQL DATA"
)

type SqlSecurity string

const (
	Sql_Security_Definer SqlSecurity = "DEFINER"
)

const (
	Sql_Security_Invoker SqlSecurity = "INVOKER"
)

type ProcedureInterface interface {
	SqlInterface
	Definer(name string) ProcedureInterface
	IfNotExists() ProcedureInterface
	Procedure(name string) ProcedureInterface
	In(name, typ string) ProcedureInterface
	Out(name, typ string) ProcedureInterface
	InOut(name, typ string) ProcedureInterface
	Comment(comment string) ProcedureInterface
	Language() ProcedureInterface
	Deterministic() ProcedureInterface
	DeterministicNot() ProcedureInterface
	SqlType(sqlType ProcedureSqlType) ProcedureInterface
	SqlSecurity(security SqlSecurity) ProcedureInterface
	RoutineBody(sql ExpressInterface) ProcedureInterface
	Alter() ProcedureInterface
}

type FunctionInterface interface {
	SqlInterface
	Definer(name string) FunctionInterface
	IfNotExists() FunctionInterface
	Function(name string) FunctionInterface
	Param(name, typ string) FunctionInterface
	Returns(typ string) FunctionInterface
	Comment(comment string) FunctionInterface
	Language() FunctionInterface
	Deterministic() FunctionInterface
	DeterministicNot() FunctionInterface
	SqlType(sqlType ProcedureSqlType) FunctionInterface
	SqlSecurity(security SqlSecurity) FunctionInterface
	RoutineBody(raw ExpressInterface) FunctionInterface
	Alter() FunctionInterface
}

type Order string

const (
	Order_None Order = "NONE"
)

const (
	Order_Asc Order = "ASC"
)

const (
	Order_Desc Order = "DESC"
)
