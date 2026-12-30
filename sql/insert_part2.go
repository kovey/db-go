package sql

import (
	ksql "github.com/kovey/db-go/v3"
)

func (i *Insert) OnDuplicateKeyUpdate(column, value string) ksql.InsertInterface {
	i.onUpdates.Append(&assignment{column: column, data: value, isData: true})
	return i
}

func (i *Insert) OnDuplicateKeyUpdateExpress(expr ksql.ExpressInterface) ksql.InsertInterface {
	i.onUpdates.Append(&assignment{expr: expr})
	return i
}

func (i *Insert) OnDuplicateKeyUpdateColumn(column, otherColumn string) ksql.InsertInterface {
	i.onUpdates.Append(&assignment{column: column, value: otherColumn, isField: true})
	return i
}

func (i *Insert) FromTable(table string) ksql.InsertInterface {
	i.fromTable = table
	i.from = nil
	return i
}
