package table

import (
	ksql "github.com/kovey/db-go/v3"
)

func (c *Column) Nullable() ksql.ColumnInterface {
	c.null = "NULL"
	return c
}

func (c *Column) AutoIncrement() ksql.ColumnInterface {
	c.autoInc = "AUTO_INCREMENT"
	return c
}

func (c *Column) Unsigned() ksql.ColumnInterface {
	c.isUnsigned = true
	return c
}

func (c *Column) UseCurrent() ksql.ColumnInterface {
	c.Default(ksql.CURRENT_TIMESTAMP)
	return c
}

func (c *Column) UseCurrentOnUpdate() ksql.ColumnInterface {
	c.Default(ksql.CURRENT_TIMESTAMP_ON_UPDATE_CURRENT_TIMESTAMP)
	return c
}

func (c *Column) Default(value string) ksql.ColumnInterface {
	if c.def != nil {
		return c
	}

	c.def = &Default{Value: value, IsKeyword: ksql.IsDefaultKeyword(value)}
	return c
}

func (c *Column) Comment(comment string) ksql.ColumnInterface {
	c.comment = comment
	return c
}
