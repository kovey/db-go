package db

import (
	ksql "github.com/kovey/db-go/v3"
	"reflect"
	"time"
)

type Data struct {
	data map[string]any
	keys []string
}

func NewData() *Data {
	return &Data{data: make(map[string]any)}
}

func (d *Data) From(o *Data) {
	o.Range(func(key string, val any) {
		d._set(key, val)
	})
}

func (d *Data) _set(key string, val any) {
	if _, ok := d.data[key]; !ok {
		d.keys = append(d.keys, key)
	}
	d.data[key] = val
}

func derefValue(val any) any {
	if val == nil {
		return nil
	}
	v := reflect.ValueOf(val)
	for v.IsValid() && v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if !v.IsValid() {
		return nil
	}
	return snapshotValue(v).Interface()
}

func snapshotValue(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		cp := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		reflect.Copy(cp, v)
		return cp
	case reflect.Map:
		if v.IsNil() {
			return v
		}
		cp := reflect.MakeMapWithSize(v.Type(), v.Len())
		iter := v.MapRange()
		for iter.Next() {
			cp.SetMapIndex(iter.Key(), iter.Value())
		}
		return cp
	default:
		return v
	}
}

func valuesEqual(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if ta, ok := a.(time.Time); ok {
		tb, ok := b.(time.Time)
		return ok && ta.Equal(tb)
	}
	return reflect.DeepEqual(a, b)
}

func (d *Data) Set(key string, val any) *Data {
	d._set(key, derefValue(val))
	return d
}

func (d *Data) Keys() []string {
	return d.keys
}

func (d *Data) Get(key string) any {
	return d.data[key]
}

func (d *Data) Range(call func(key string, val any)) {
	for _, key := range d.keys {
		call(key, d.data[key])
	}
}

func (d *Data) Changed(key string, val any) bool {
	old, ok := d.data[key]
	if !ok {
		return true
	}

	return !valuesEqual(old, derefValue(val))
}

func (d *Data) Empty() bool {
	return len(d.keys) == 0
}

type Map[K comparable, T any] struct {
	data map[K]T
	keys []K
}

func NewMap[K comparable, T any]() *Map[K, T] {
	return &Map[K, T]{data: make(map[K]T)}
}

func (d *Map[K, T]) Set(key K, val T) *Map[K, T] {
	if _, ok := d.data[key]; !ok {
		d.keys = append(d.keys, key)
	}

	d.data[key] = val
	return d
}

func (d *Map[K, T]) Keys() []K {
	return d.keys
}

func (d *Map[K, T]) Get(key K) T {
	return d.data[key]
}

func (d *Map[K, T]) Range(call func(key K, val T)) {
	for _, key := range d.keys {
		call(key, d.data[key])
	}
}

func (d *Map[K, T]) Values() []T {
	values := make([]T, len(d.keys))
	for i, key := range d.keys {
		values[i] = d.Get(key)
	}

	return values
}

func (m *Map[K, T]) Has(key K) bool {
	_, ok := m.data[key]
	return ok
}

func (m *Map[K, T]) GetBy(seq int) T {
	if seq < 0 || seq >= len(m.keys) {
		var val T
		return val
	}

	return m.Get(m.keys[seq])
}

type PageInfo[T ksql.RowInterface] struct {
	list       []T
	totalCount uint64
	totalPage  uint64
}

func NewPageInfo[T ksql.RowInterface](list []T) *PageInfo[T] {
	return &PageInfo[T]{list: list}
}
