package operator

import "strings"

func Quote(name string, builder *strings.Builder) {
	builder.WriteString("'")
	builder.WriteString(escapeQuote(name))
	builder.WriteString("'")
}

func escapeQuote(name string) string {
	name = strings.ReplaceAll(name, `\`, `\\`)
	return strings.ReplaceAll(name, `'`, `''`)
}

func Backtick(name string, builder *strings.Builder) {
	if strings.HasPrefix(name, "(") {
		builder.WriteString(name)
		return
	}

	builder.WriteString("`")
	builder.WriteString(strings.ReplaceAll(name, "`", "``"))
	builder.WriteString("`")
}

func Column(column string, builder *strings.Builder) {
	if strings.HasPrefix(column, "(") {
		builder.WriteString(column)
		return
	}

	if strings.Contains(column, ".") {
		info := strings.Split(column, ".")
		for i, part := range info {
			if i > 0 {
				builder.WriteString(".")
			}
			Backtick(part, builder)
		}
		return
	}

	Backtick(column, builder)
}

func BuildPureString(value string, builder *strings.Builder) {
	if value == "" {
		return
	}

	builder.WriteString(" ")
	builder.WriteString(value)
}

func BuildQuoteString(value string, builder *strings.Builder) {
	if value == "" {
		return
	}

	builder.WriteString(" ")
	Quote(value, builder)
}

func BuildBacktickString(value string, builder *strings.Builder) {
	if value == "" {
		return
	}

	builder.WriteString(" ")
	Backtick(value, builder)
}

func BuildColumnString(value string, builder *strings.Builder) {
	if value == "" {
		return
	}

	builder.WriteString(" ")
	Column(value, builder)
}
