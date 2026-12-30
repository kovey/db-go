package sql

import (
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/sql/table"
)

func (a *Alter) AddDecimal(column string, length, scale int) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Decimal, length, scale)
}

func (a *Alter) AddDouble(column string, length, scale int) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Double, length, scale)
}

func (a *Alter) AddFloat(column string, length, scale int) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Float, length, scale)
}

func (a *Alter) AddBinary(column string, length int) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Binary, length, 0)
}

func (a *Alter) AddGeoMetry(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_GeoMetry, 0, 0)
}

func (a *Alter) AddPolygon(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Polygon, 0, 0)
}

func (a *Alter) AddPoint(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Point, 0, 0)
}

func (a *Alter) AddLineString(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_LineString, 0, 0)
}

func (a *Alter) AddBlob(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Blob, 0, 0)
}

func (a *Alter) AddText(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Text, 0, 0)
}

func (a *Alter) AddSet(column string, sets []string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Set, 0, 0, sets...)
}

func (a *Alter) AddEnum(column string, options []string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Enum, 0, 0, options...)
}

func (a *Alter) AddDate(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Date, 0, 0)
}

func (a *Alter) AddDateTime(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_DateTime, 0, 0)
}

func (a *Alter) AddTimestamp(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Timestamp, 0, 0)
}

func (a *Alter) AddSmallInt(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_SmallInt, 3, 0)
}

func (a *Alter) AddTinyInt(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_TinyInt, 1, 0)
}

func (a *Alter) AddBigInt(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_BigInt, 20, 0)
}

func (a *Alter) AddInt(column string) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_Int, 11, 0)
}

func (a *Alter) AddString(column string, length int) ksql.ColumnInterface {
	return a.AddColumn(column, table.Type_VarChar, length, 0)
}
