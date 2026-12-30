package table

import (
	"strings"
)

const (
	Type_Blob = "BLOB"
)

const (
	Type_Text = "TEXT"
)

const (
	Type_MediumBlob = "MEDIUMBLOB"
)

const (
	Type_MediumText = "MEDIUMTEXT"
)

const (
	Type_LongBlob = "LONGBLOB"
)

const (
	Type_LongText = "LONGTEXT"
)

const (
	Type_GeoMetry = "GEOMETRY"
)

const (
	Type_Point = "POINT"
)

const (
	Type_LineString = "LINESTRING"
)

const (
	Type_Polygon = "POLYGON"
)

const (
	Type_MultiPoint = "MULTIPOINT"
)

const (
	Type_MultiLineString = "MULTILINESTRING"
)

const (
	Type_MultiPolygon = "MULTIPOLYGON"
)

const (
	Type_GeoMetryCollection = "GEOMETRYCOLLECTION"
)

const (
	Type_Json = "JSON"
)

const (
	Type_Enum = "ENUM"
)

const (
	Type_Set = "SET"
)

func ParseType(t string, length, scale int, sets ...string) *ColumnType {
	t = strings.ToUpper(t)
	var c *ColumnType
	switch t {
	case Type_DateTime, Type_Timestamp:
		fsp := scale
		if fsp == 0 && length > 0 && length <= 6 {
			fsp = length
		}
		c = &ColumnType{Name: t, Type: Scale_Type_Zero}
		if fsp > 0 && fsp <= 6 {
			c.Type = Scale_Type_One
			c.Length = fsp
		}
	case Type_Bit, Type_TinyInt, Type_SmallInt, Type_MediumInt, Type_Int, Type_BigInt, Type_Time,
		Type_Year, Type_Char, Type_VarChar, Type_Binary, Type_VarBinary:
		c = &ColumnType{Name: t, Type: Scale_Type_One, Length: length, Scale: scale}
	case Type_Decimal, Type_Float, Type_Double:
		c = &ColumnType{Name: t, Type: Scale_Type_Two, Length: length, Scale: scale}
	case Type_Date, Type_TinyBlob, Type_TinyText, Type_Blob, Type_Text, Type_MediumBlob, Type_MediumText, Type_LongBlob,
		Type_LongText, Type_GeoMetry, Type_Point, Type_LineString, Type_Polygon, Type_MultiPoint,
		Type_MultiLineString, Type_MultiPolygon, Type_GeoMetryCollection, Type_Json:
		c = &ColumnType{Name: t, Type: Scale_Type_Zero, Length: length, Scale: scale}
	case Type_Enum, Type_Set:
		c = &ColumnType{Name: t, Type: Scale_Type_More, Length: length, Scale: scale}
	}

	if c != nil {
		c.Set(sets...)
	}

	return c
}

func isInteger(t string) bool {
	switch strings.ToUpper(t) {
	case Type_TinyInt, Type_SmallInt, Type_MediumInt, Type_Int, Type_BigInt:
		return true
	default:
		return false
	}
}

func isNumeric(t string) bool {
	if isInteger(t) {
		return true
	}

	switch strings.ToUpper(t) {
	case Type_Decimal, Type_Float, Type_Double:
		return true
	default:
		return false
	}
}
