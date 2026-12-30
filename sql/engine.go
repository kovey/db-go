package sql

import (
	"fmt"
	"strings"
	"time"

	ksql "github.com/kovey/db-go/v3"
)

type StringInterface interface {
	String() string
}

type Engine struct {
	quote      string
	timeFormat string
}

func NewEngine(quote, timeFormat string) *Engine {
	return &Engine{quote: quote, timeFormat: timeFormat}
}

func DefaultEngine() *Engine {
	return NewEngine("'", time.DateTime)
}

func (e *Engine) Format(sql ksql.SqlInterface) string {
	return e.formatTemplate(sql.Prepare(), sql.Binds(), e.value)
}

func (e *Engine) FormatRaw(sql ksql.ExpressInterface) string {
	return e.formatTemplate(sql.Statement(), sql.Binds(), e.value)
}

func (e *Engine) formatOriginal(sql ksql.SqlInterface) string {
	return e.formatTemplate(sql.Prepare(), sql.Binds(), e.valueNotQuote)
}

func (e *Engine) formatOriginalRaw(sql ksql.ExpressInterface) string {
	return e.formatTemplate(sql.Statement(), sql.Binds(), e.valueNotQuote)
}

func (e *Engine) formatTemplate(tpl string, binds []any, format func(any) string) string {
	scanner := &templateScanner{tpl: tpl, binds: binds, format: format, state: 'n'}
	return scanner.scan()
}

type templateScanner struct {
	tpl       string
	binds     []any
	format    func(any) string
	builder   strings.Builder
	bindIndex int
	state     byte
}

func (s *templateScanner) scan() string {
	for i := 0; i < len(s.tpl); i++ {
		switch s.state {
		case 'n':
			i = s.scanNormal(i)
		case '\'':
			i = s.scanSingle(i)
		case '"':
			i = s.scanDouble(i)
		case '`':
			i = s.scanBacktick(i)
		case 'l':
			s.builder.WriteByte(s.tpl[i])
			if s.tpl[i] == '\n' {
				s.state = 'n'
			}
		case 'b':
			i = s.scanBlockComment(i)
		}
	}
	return s.builder.String()
}

func (s *templateScanner) scanNormal(i int) int {
	c := s.tpl[i]
	switch c {
	case '\'', '"', '`':
		s.state = c
		s.builder.WriteByte(c)
	case '#':
		s.state = 'l'
		s.builder.WriteByte(c)
	case '-':
		if i+1 < len(s.tpl) && s.tpl[i+1] == '-' {
			s.state = 'l'
			s.builder.WriteString("--")
			return i + 1
		}
		s.builder.WriteByte(c)
	case '/':
		if i+1 < len(s.tpl) && s.tpl[i+1] == '*' {
			s.state = 'b'
			s.builder.WriteString("/*")
			return i + 1
		}
		s.builder.WriteByte(c)
	case '?':
		if s.bindIndex < len(s.binds) {
			s.builder.WriteString(s.format(s.binds[s.bindIndex]))
			s.bindIndex++
			return i
		}
		s.builder.WriteByte(c)
	default:
		s.builder.WriteByte(c)
	}
	return i
}

func (s *templateScanner) scanSingle(i int) int {
	c := s.tpl[i]
	s.builder.WriteByte(c)
	if c == '\\' && i+1 < len(s.tpl) {
		s.builder.WriteByte(s.tpl[i+1])
		return i + 1
	}
	if c != '\'' {
		return i
	}
	if i+1 < len(s.tpl) && s.tpl[i+1] == '\'' {
		s.builder.WriteByte('\'')
		return i + 1
	}
	s.state = 'n'
	return i
}

func (s *templateScanner) scanDouble(i int) int {
	c := s.tpl[i]
	s.builder.WriteByte(c)
	if c == '\\' && i+1 < len(s.tpl) {
		s.builder.WriteByte(s.tpl[i+1])
		return i + 1
	}
	if c == '"' {
		s.state = 'n'
	}
	return i
}

func (s *templateScanner) scanBacktick(i int) int {
	c := s.tpl[i]
	s.builder.WriteByte(c)
	if c != '`' {
		return i
	}
	if i+1 < len(s.tpl) && s.tpl[i+1] == '`' {
		s.builder.WriteByte('`')
		return i + 1
	}
	s.state = 'n'
	return i
}

func (s *templateScanner) scanBlockComment(i int) int {
	c := s.tpl[i]
	s.builder.WriteByte(c)
	if c == '*' && i+1 < len(s.tpl) && s.tpl[i+1] == '/' {
		s.builder.WriteByte('/')
		s.state = 'n'
		return i + 1
	}
	return i
}

func (e *Engine) value(val any) string {
	if out, ok := e.valuePtr(val); ok {
		return out
	}
	switch tmp := val.(type) {
	case nil:
		return "NULL"
	case string:
		return fmt.Sprintf("%s%s%s", e.quote, escapeEngineString(tmp), e.quote)
	case []byte:
		return fmt.Sprintf("%s%s%s", e.quote, escapeEngineString(string(tmp)), e.quote)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", tmp)
	case float32, float64:
		return fmt.Sprintf("%f", tmp)
	case time.Time:
		return fmt.Sprintf("%s%s%s", e.quote, tmp.Format(e.timeFormat), e.quote)
	case bool:
		return fmt.Sprintf("%t", tmp)
	default:
		if s, ok := val.(StringInterface); ok {
			return fmt.Sprintf("%s%s%s", e.quote, escapeEngineString(s.String()), e.quote)
		}

		return fmt.Sprintf("%v", tmp)
	}
}

func escapeEngineString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, `'`, `''`)
}

func (e *Engine) valueNotQuote(val any) string {
	switch tmp := val.(type) {
	case string:
		return fmt.Sprintf("%s", tmp)
	case *string:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%s", *tmp)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", tmp)
	case float32, float64:
		return fmt.Sprintf("%f", tmp)
	case *int:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", *tmp)
	case *int8:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", *tmp)
	case *int16:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", *tmp)
	case *int32:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", *tmp)
	case *int64:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", *tmp)
	case *uint:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", *tmp)
	case *uint8:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", *tmp)
	case *uint16:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", *tmp)
	case *uint32:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", *tmp)
	case *uint64:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%d", *tmp)
	case *float32:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%f", *tmp)
	case *float64:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%f", *tmp)
	case time.Time:
		return fmt.Sprintf("%s", tmp.Format(e.timeFormat))
	case *time.Time:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%s", tmp.Format(e.timeFormat))
	case bool:
		return fmt.Sprintf("%t", tmp)
	case *bool:
		if tmp == nil {
			return "NULL"
		}
		return fmt.Sprintf("%t", *tmp)
	default:
		if s, ok := val.(StringInterface); ok {
			return fmt.Sprintf("%s", s.String())
		}

		return fmt.Sprintf("%v", tmp)
	}
}
