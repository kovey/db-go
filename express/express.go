package express

import (
	"strings"

	ksql "github.com/kovey/db-go/v3"
)

type Statement struct {
	raw   string
	binds []any
	typ   ksql.SqlType
}

func NewStatement(raw string, binds []any) *Statement {
	s := &Statement{raw: raw, binds: binds, typ: ksql.Sql_Type_Query}
	s.parse()
	return s
}

func (s *Statement) parse() {
	raw := strings.TrimSpace(s.raw)
	if raw == "" {
		s.typ = ksql.Sql_Type_Query
		return
	}

	upper := strings.ToUpper(raw)
	token := upper
	if idx := strings.IndexAny(upper, " \t\r\n("); idx >= 0 {
		token = upper[:idx]
	}

	switch token {
	case "SELECT", "SHOW", "DESCRIBE", "DESC", "EXPLAIN", "WITH", "VALUES":
		s.typ = ksql.Sql_Type_Query
	case "INSERT":
		s.typ = ksql.Sql_Type_Insert
	case "UPDATE":
		s.typ = ksql.Sql_Type_Update
	case "DELETE":
		s.typ = ksql.Sql_Type_Delete
	case "DROP":
		s.typ = ksql.Sql_Type_Drop
	case "ALTER":
		s.typ = ksql.Sql_Type_Alter
	case "CREATE":
		s.typ = ksql.Sql_Type_Create
	case "SAVEPOINT":
		s.typ = ksql.Sql_Type_Save_Point
	case "RELEASE":
		s.typ = ksql.Sql_Type_Release
	case "ROLLBACK":
		s.typ = ksql.Sql_Type_Rollback
	case "REPLACE":
		s.typ = ksql.Sql_Type_Replace
	case "TRUNCATE":
		s.typ = ksql.Sql_Type_Truncate
	case "SET":
		s.typ = ksql.Sql_Type_Set
	case "CALL":
		s.typ = ksql.Sql_Type_Call
	default:
		s.typ = ksql.Sql_Type_Other
	}
}

func (s *Statement) Statement() string {
	return s.raw
}

func (s *Statement) Binds() []any {
	return s.binds
}

func (s *Statement) IsExec() bool {
	return s.typ != ksql.Sql_Type_Query
}

func (s *Statement) Type() ksql.SqlType {
	return s.typ
}
