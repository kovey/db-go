package sql

import (
	"fmt"
	"time"
)

func (e *Engine) valuePtr(val any) (string, bool) {
	switch tmp := val.(type) {
	case *string:
		if tmp == nil {
			return "NULL", true
		}
		return fmt.Sprintf("%s%s%s", e.quote, escapeEngineString(*tmp), e.quote), true
	case *int:
		return e.derefInt(tmp, func(v any) string { return fmt.Sprintf("%d", v) }), true
	case *int8:
		return e.derefInt(tmp, func(v any) string { return fmt.Sprintf("%d", v) }), true
	case *int16:
		return e.derefInt(tmp, func(v any) string { return fmt.Sprintf("%d", v) }), true
	case *int32:
		return e.derefInt(tmp, func(v any) string { return fmt.Sprintf("%d", v) }), true
	case *int64:
		return e.derefInt(tmp, func(v any) string { return fmt.Sprintf("%d", v) }), true
	case *uint:
		return e.derefInt(tmp, func(v any) string { return fmt.Sprintf("%d", v) }), true
	case *uint8:
		return e.derefInt(tmp, func(v any) string { return fmt.Sprintf("%d", v) }), true
	case *uint16:
		return e.derefInt(tmp, func(v any) string { return fmt.Sprintf("%d", v) }), true
	case *uint32:
		return e.derefInt(tmp, func(v any) string { return fmt.Sprintf("%d", v) }), true
	case *uint64:
		return e.derefInt(tmp, func(v any) string { return fmt.Sprintf("%d", v) }), true
	case *float32:
		if tmp == nil {
			return "NULL", true
		}
		return fmt.Sprintf("%f", *tmp), true
	case *float64:
		if tmp == nil {
			return "NULL", true
		}
		return fmt.Sprintf("%f", *tmp), true
	case *time.Time:
		if tmp == nil {
			return "NULL", true
		}
		return fmt.Sprintf("%s%s%s", e.quote, tmp.Format(e.timeFormat), e.quote), true
	case *bool:
		if tmp == nil {
			return "NULL", true
		}
		return fmt.Sprintf("%t", *tmp), true
	}
	return "", false
}

func (e *Engine) derefInt(val any, format func(any) string) string {
	if val == nil {
		return "NULL"
	}
	switch tmp := val.(type) {
	case *int:
		if tmp == nil {
			return "NULL"
		}
		return format(*tmp)
	case *int8:
		if tmp == nil {
			return "NULL"
		}
		return format(*tmp)
	case *int16:
		if tmp == nil {
			return "NULL"
		}
		return format(*tmp)
	case *int32:
		if tmp == nil {
			return "NULL"
		}
		return format(*tmp)
	case *int64:
		if tmp == nil {
			return "NULL"
		}
		return format(*tmp)
	case *uint:
		if tmp == nil {
			return "NULL"
		}
		return format(*tmp)
	case *uint8:
		if tmp == nil {
			return "NULL"
		}
		return format(*tmp)
	case *uint16:
		if tmp == nil {
			return "NULL"
		}
		return format(*tmp)
	case *uint32:
		if tmp == nil {
			return "NULL"
		}
		return format(*tmp)
	case *uint64:
		if tmp == nil {
			return "NULL"
		}
		return format(*tmp)
	}
	return "NULL"
}
