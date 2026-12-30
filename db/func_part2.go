package db

import (
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/sql"
)

var NewCreateTable NewCreateTableFun = func() ksql.CreateTableInterface {
	return sql.NewTable()
}

var NewAlterTable NewAlterTableFun = func() ksql.AlterInterface {
	return sql.NewAlter()
}

var NewTable NewTableFun = func() ksql.TableInterface {
	return NewTableBuilder()
}

var NewDo NewDoFun = func() ksql.DoInterface {
	return sql.NewDo()
}

func ToList[T any](data []T) []any {
	tmp := make([]any, len(data))
	for i, v := range data {
		tmp[i] = v
	}

	return tmp
}
