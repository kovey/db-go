package sharding

import (
	"context"
	"database/sql"
	"errors"
	ksql "github.com/kovey/db-go/v3"
)

func (c *Connection) Transaction(ctx context.Context, keys []any, call func(ctx context.Context, conn ConnectionInterface) error) ksql.TxError {
	return c.TransactionBy(ctx, keys, nil, call)
}

func (c *Connection) TransactionBy(ctx context.Context, keys []any, options *sql.TxOptions, call func(ctx context.Context, conn ConnectionInterface) error) ksql.TxError {
	if len(keys) == 0 {
		return newTxErr().AppendBegin(errors.New("transaction keys is empty"), nil)
	}
	c._keys(keys)
	if err := c.Begin(ctx, options); err != nil {
		return err
	}

	defer func() {
		if r := recover(); r != nil {
			_ = c.Rollback(ctx)
			panic(r)
		}
	}()

	if err := call(ctx, c); err != nil {
		if txErr := c.Rollback(ctx); txErr != nil {
			if tmp, ok := txErr.(*TxErr); ok {
				return tmp.AppendCall(err)
			}
			return newTxErr().AppendRollback(nil, txErr).AppendCall(err)
		}

		return newTxErr().AppendCall(err)
	}

	return c.Commit(ctx)
}

func (c *Connection) ScanRaw(key any, ctx context.Context, raw ksql.ExpressInterface, data ...any) error {
	return c.Get(key).ScanRaw(ctx, raw, data...)
}
