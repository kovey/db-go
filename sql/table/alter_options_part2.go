package table

import (
	"github.com/kovey/db-go/v3/sql/operator"
	"strings"
)

func (a *AlterOption) IsField() *AlterOption {
	a.isStr = false
	a.isField = true
	return a
}

func (a *AlterOption) Build(builder *strings.Builder) {
	canAddSpace := false
	if a.method != "" {
		builder.WriteString(a.method)
		canAddSpace = true
	}

	if a.prefix != "" {
		if canAddSpace {
			builder.WriteString(" ")
		}

		builder.WriteString(a.prefix)
		canAddSpace = true
	}

	if a.value != "" {
		if canAddSpace {
			builder.WriteString(" ")
		}

		if a.isStr {
			operator.Quote(a.value, builder)
		} else if a.isField {
			operator.Backtick(a.value, builder)
		} else {
			builder.WriteString(a.value)
		}
	}
}
