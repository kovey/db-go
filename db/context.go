package db

import (
	"context"

	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/logger"
)

type traceKey struct{}

var traceCtxKey = traceKey{}

type Context struct {
	context.Context
	logInfo    []*logger.LogInfo
	isStarting bool
	traceId    string
	endIndex   int
}

func extractTraceId(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if t, ok := ctx.(ksql.TraceInterface); ok {
		return t.TraceId()
	}
	if t, ok := ctx.(interface{ TraceId() string }); ok {
		return t.TraceId()
	}
	if val, ok := ctx.Value(traceCtxKey).(string); ok {
		return val
	}
	return ""
}

func NewContext(ctx context.Context) ksql.ContextInterface {
	if ctx == nil {
		ctx = context.Background()
	}

	return &Context{Context: ctx, endIndex: -1, traceId: extractTraceId(ctx)}
}

func (c *Context) TraceId() string {
	return c.traceId
}

func (c *Context) Value(key any) any {
	if key == traceCtxKey {
		return c.traceId
	}
	return c.Context.Value(key)
}

func (c *Context) WithTraceId(traceId string) ksql.ContextInterface {
	if c.isStarting {
		return c
	}

	cp := *c
	cp.traceId = traceId
	cp.logInfo = nil
	cp.endIndex = -1
	cp.isStarting = false
	return &cp
}

func (c *Context) SqlLogStart(sql ksql.SqlInterface) {
	if !logOpen.Load() {
		return
	}

	c.isStarting = true
	info := logger.NewLogInfo()
	info.Start(c.traceId)
	info.ExecSql(sql)
	c.logInfo = append(c.logInfo, info)
	c.endIndex++
}

func (c *Context) RawSqlLogStart(sql ksql.ExpressInterface) {
	if !logOpen.Load() {
		return
	}

	c.isStarting = true
	info := logger.NewLogInfo()
	info.Start(c.traceId)
	info.ExecRawSql(sql)
	c.logInfo = append(c.logInfo, info)
	c.endIndex++
}

func (c *Context) reset() {
	c.isStarting = false
	c.endIndex = -1
	c.logInfo = nil
}

func (c *Context) SqlLogEnd() {
	if c.endIndex < 0 {
		return
	}

	info := c.logInfo[c.endIndex]
	info.End()
	logger.Append(info.Encode())
	c.endIndex--
	if c.endIndex < 0 {
		c.reset()
	}
}
