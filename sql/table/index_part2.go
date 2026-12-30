package table

import (
	ksql "github.com/kovey/db-go/v3"
)

func (i *Index) Reference(table string) ksql.ColumnReferenceInterface {
	i.reference = NewColumnReference(table)
	return i.reference
}
