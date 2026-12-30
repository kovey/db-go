package ksql

import (
	"context"
)

type ScanInterface interface {
	Scan(...any) error
}

type EngineInterface interface {
	Format(SqlInterface) string
	FormatRaw(ExpressInterface) string
}

type TraceInterface interface {
	TraceId() string
}

type ContextInterface interface {
	context.Context
	SqlLogStart(sql SqlInterface)
	RawSqlLogStart(sql ExpressInterface)
	SqlLogEnd()
	WithTraceId(traceId string) ContextInterface
}

type IntervalUnit string

const (
	Interval_Year IntervalUnit = "YEAR"
)

const (
	Interval_Quarter IntervalUnit = "QUARTER"
)

const (
	Interval_Month IntervalUnit = "MONTH"
)

const (
	Interval_Day IntervalUnit = "DAY"
)

const (
	Interval_Hour IntervalUnit = "HOUR"
)

const (
	Interval_Minute IntervalUnit = "MINUTE"
)

const (
	Interval_Week IntervalUnit = "WEEK"
)

const (
	Interval_Second IntervalUnit = "SECOND"
)

const (
	Interval_Year_Month IntervalUnit = "YEAR_MONTH"
)

const (
	Interval_Day_Hour IntervalUnit = "DAY_HOUR"
)

const (
	Interval_Day_Minute IntervalUnit = "DAY_MINUTE"
)

const (
	Interval_Day_Second IntervalUnit = "DAY_SECOND"
)

const (
	Interval_Hour_Minute IntervalUnit = "HOUR_MINUTE"
)

const (
	Interval_Hour_Second IntervalUnit = "HOUR_SECOND"
)

const (
	Interval_Minute_Second IntervalUnit = "MINUTE_SECOND"
)
