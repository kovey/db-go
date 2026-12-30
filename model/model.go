package model

import (
	"context"
	"errors"
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/db"
)

var Err_Affect_No_Rows = errors.New("affect no rows")

var Err_Model_Not_Initialized = errors.New("model not initialized")

type PrimaryType byte

const (
	Type_Int PrimaryType = 1
)

const (
	Type_Str PrimaryType = 2
)

type Model struct {
	table         string
	conn          ksql.ConnectionInterface
	primaryId     string
	primaryType   PrimaryType
	isAutoInc     bool
	fromFecth     bool
	isInitialized bool
	data          *db.Data
	shardingType  ksql.Sharding
}

func NewModel(table, primaryId string, t PrimaryType) *Model {
	return &Model{table: table, primaryId: primaryId, primaryType: t, isAutoInc: true, isInitialized: false, data: db.NewData(), shardingType: ksql.Sharding_None}
}

func (m *Model) OnUpdateBefore(conn ksql.ConnectionInterface) error { return nil }

func (m *Model) OnUpdateAfter(conn ksql.ConnectionInterface) error { return nil }

func (m *Model) OnCreateBefore(conn ksql.ConnectionInterface) error { return nil }

func (m *Model) OnCreateAfter(conn ksql.ConnectionInterface) error { return nil }

func (m *Model) OnDeleteBefore(conn ksql.ConnectionInterface) error { return nil }

func (m *Model) OnDeleteAfter(conn ksql.ConnectionInterface) error { return nil }

func (m *Model) Empty() bool {
	return !m.isInitialized
}

func (m *Model) SetTable(table string) {
	m.table = table
}

func (m *Model) Columns() []string {
	return nil
}

func (m *Model) Values() []any {
	return nil
}

func (m *Model) Clone() ksql.RowInterface {
	return nil
}

func (m *Model) Save(ctx context.Context) error {
	return nil
}

func (m *Model) Delete(ctx context.Context) error {
	return nil
}
