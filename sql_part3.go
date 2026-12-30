package ksql

import (
	"fmt"
	"strings"
	"time"
)

const (
	Eq Op = "="
)

const (
	Le Op = "<="
)

const (
	Lt Op = "<"
)

const (
	Ge Op = ">="
)

const (
	Gt Op = ">"
)

const (
	Like Op = "LIKE"
)

const (
	Neq Op = "<>"
)

const (
	NotEq Op = "!="
)

const (
	NotLike Op = "NOT LIKE"
)

const (
	Regexp Op = "REGEXP"
)

const (
	NotRegexp Op = "NOT REGEXP"
)

var ops = map[Op]byte{
	Eq:        1,
	Le:        1,
	Lt:        1,
	Ge:        1,
	Gt:        1,
	Like:      1,
	Neq:       1,
	NotEq:     1,
	NotLike:   1,
	Regexp:    1,
	NotRegexp: 1,
}

func SupportOp(op Op) bool {
	_, ok := ops[Op(strings.ToUpper(string(op)))]
	return ok
}

type Sharding byte

const (
	Sharding_None Sharding = 0
)

const (
	Sharding_Day Sharding = 1
)

const (
	Sharding_Month Sharding = 2
)

func FormatSharding(table string, sharding Sharding) string {
	switch sharding {
	case Sharding_Day:
		return fmt.Sprintf("%s_%s", table, time.Now().Format(Day_Format))
	case Sharding_Month:
		return fmt.Sprintf("%s_%s", table, time.Now().Format(Month_Format))
	default:
		return table
	}
}

const (
	Day_Format = "20060102"
)

const (
	Month_Format = "200601"
)

type ShardingInterface interface {
	Sharding(Sharding)
}
