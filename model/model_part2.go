package model

import (
	"context"
	"fmt"
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/db"
)

func (m *Model) Scan(s ksql.ScanInterface, r ksql.RowInterface) error {
	if err := s.Scan(r.Values()...); err != nil {
		return err
	}

	m.isInitialized = true
	m.fromFecth = true
	values := r.Values()
	tmp, ok := r.(ksql.ModelInterface)
	if !ok {
		return nil
	}

	columns := tmp.Columns()
	if len(columns) != len(values) {
		return fmt.Errorf("model columns(%d) and values(%d) length mismatch", len(columns), len(values))
	}
	for i, column := range columns {
		m.data.Set(column, values[i])
	}

	return nil
}

func (m *Model) Sharding(sharding ksql.Sharding) {
	m.shardingType = sharding
}

func (m *Model) Table() string {
	return ksql.FormatSharding(m.table, m.shardingType)
}

func (m *Model) WithConn(conn ksql.ConnectionInterface) {
	m.conn = conn
}

func (m *Model) Conn() ksql.ConnectionInterface {
	return m.conn
}

func (m *Model) NoAutoInc() {
	m.isAutoInc = false
}

func (m *Model) PrimaryId() string {
	return m.primaryId
}

func (m *Model) setPrimary(model ksql.ModelInterface, id int64) {
	if !m.isAutoInc || m.primaryType != Type_Int {
		return
	}

	for i, column := range model.Columns() {
		if column != m.primaryId {
			continue
		}
		val := model.Values()[i]
		setPrimaryValue(val, id)
		m.data.Set(m.primaryId, val)
		return
	}
}

func setPrimaryValue(val any, id int64) {
	switch tmp := val.(type) {
	case *int:
		*tmp = int(id)
	case **int:
		v := int(id)
		*tmp = &v
	case *int8:
		*tmp = int8(id)
	case **int8:
		v := int8(id)
		*tmp = &v
	case *int16:
		*tmp = int16(id)
	case **int16:
		v := int16(id)
		*tmp = &v
	case *int32:
		*tmp = int32(id)
	case **int32:
		v := int32(id)
		*tmp = &v
	case *int64:
		*tmp = id
	case **int64:
		v := id
		*tmp = &v
	case *uint:
		*tmp = uint(id)
	case **uint:
		v := uint(id)
		*tmp = &v
	case *uint8:
		*tmp = uint8(id)
	case **uint8:
		v := uint8(id)
		*tmp = &v
	case *uint16:
		*tmp = uint16(id)
	case **uint16:
		v := uint16(id)
		*tmp = &v
	case *uint32:
		*tmp = uint32(id)
	case **uint32:
		v := uint32(id)
		*tmp = &v
	case *uint64:
		*tmp = uint64(id)
	case **uint64:
		v := uint64(id)
		*tmp = &v
	}
}

func (m *Model) hasChanged(model ksql.ModelInterface) bool {
	columns := model.Columns()
	values := model.Values()
	for i, column := range columns {
		if m.data.Changed(column, values[i]) {
			return true
		}
	}

	return false
}

func (m *Model) toData(model ksql.ModelInterface) *db.Data {
	data := db.NewData()
	columns := model.Columns()
	values := model.Values()
	for i, column := range columns {
		if !m.data.Changed(column, values[i]) {
			continue
		}

		data.Set(column, values[i])
	}

	return data
}

func (m *Model) insert(ctx context.Context, data *db.Data) (int64, error) {
	op := db.NewInsert()
	op.Table(m.Table())
	data.Range(func(key string, val any) {
		if m.isAutoInc && key == m.primaryId {
			return
		}

		op.Add(key, val)
	})

	if m.conn == nil {
		return db.Exec(ctx, op)
	}

	return m.conn.Insert(ctx, op)
}

func (m *Model) update(ctx context.Context, data *db.Data) (int64, error) {
	w := db.NewWhere()
	w.Where(m.primaryId, "=", m.data.Get(m.primaryId))
	u := db.NewUpdate()
	u.Table(m.Table())
	data.Range(func(key string, val any) {
		if key == m.primaryId {
			return
		}

		u.Set(key, val)
	})
	u.Where(w)
	if m.conn == nil {
		return db.Exec(ctx, u)
	}

	return m.conn.Update(ctx, u)
}

func (m *Model) _conn() ksql.ConnectionInterface {
	if m.conn == nil {
		database, _ := db.Get()
		return database
	}

	return m.conn
}

func (m *Model) SaveBy(ctx context.Context, model ksql.ModelInterface) error {
	if !m.hasChanged(model) {
		return nil
	}

	if !m.fromFecth {
		if err := m.OnCreateBefore(m._conn()); err != nil {
			return err
		}
	} else {
		if err := m.OnUpdateBefore(m._conn()); err != nil {
			return err
		}
	}

	data := m.toData(model)
	if !m.fromFecth {
		id, err := m.insert(ctx, data)
		if err != nil {
			return err
		}

		m.data.From(data)
		m.setPrimary(model, id)
		m.fromFecth = true
		m.isInitialized = true
		return m.OnCreateAfter(m._conn())
	}

	id, err := m.update(ctx, data)
	if err != nil {
		return err
	}

	_ = id
	m.data.From(data)
	return m.OnUpdateAfter(m._conn())
}

func (m *Model) primaryValue(model ksql.ModelInterface) any {
	columns := model.Columns()
	for i, val := range model.Values() {
		if i < len(columns) && columns[i] == m.primaryId {
			return val
		}
	}

	return nil
}

func (m *Model) DeleteBy(ctx context.Context, model ksql.ModelInterface) error {
	if !m.isInitialized {
		return Err_Model_Not_Initialized
	}
	if err := m.OnDeleteBefore(m._conn()); err != nil {
		return err
	}

	w := db.NewWhere()
	w.Where(m.primaryId, "=", m.primaryValue(model))
	op := db.NewDelete()
	op.Table(m.Table()).Where(w)
	var id int64
	var err error
	if m.conn == nil {
		id, err = db.Exec(ctx, op)
	} else {
		id, err = m.conn.Delete(ctx, op)
	}
	if err != nil {
		return err
	}

	if id == 0 {
		return Err_Affect_No_Rows
	}

	return m.OnDeleteAfter(m._conn())
}

func Rows[T ksql.ModelInterface](models *[]T) ksql.BuilderInterface[T] {
	return db.Models(models)
}

func Row[T ksql.ModelInterface](model T) ksql.BuilderInterface[T] {
	return db.Model(model)
}
