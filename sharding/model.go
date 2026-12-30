package sharding

import (
	"fmt"

	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/db"
	"github.com/kovey/db-go/v3/model"
)

type Model struct {
	*model.Model
	key       any
	baseTable string
}

func NewModel(table, primaryId string, t model.PrimaryType) *Model {
	return &Model{Model: model.NewModel(table, primaryId, t), baseTable: table}
}

func (m *Model) Key() any {
	return m.key
}

func (m *Model) WithKey(key any) {
	m.key = key
	node := 0
	if database != nil {
		node = database.node(key)
	}
	m.SetTable(fmt.Sprintf("%s_%d", m.baseTable, node))
}

func Rows[T ModelInterface](key any, models *[]T) ksql.BuilderInterface[T] {
	var m T
	tmp := m.Clone().(T)
	tmp.WithKey(key)
	builder := db.ShardingModels(tmp.Table(), models).WithConn(database.conn(key))
	builder.OnRow(func(row ksql.RowInterface) {
		if item, ok := row.(ShardingInterface); ok {
			item.WithKey(key)
		}
	})
	return builder
}

func Row[T ModelInterface](key any, model T) ksql.BuilderInterface[T] {
	return RowBy(key, model, database)
}

func RowBy[T ModelInterface](key any, model T, conn ConnectionInterface) ksql.BuilderInterface[T] {
	model.WithKey(key)
	return db.Model(model).WithConn(conn.Get(key))
}
