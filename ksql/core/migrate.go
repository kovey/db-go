package core

import (
	"context"
	"fmt"
	"sort"
	"time"

	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/db"
	"github.com/kovey/db-go/v3/migplug"
	"github.com/kovey/debug-go/debug"
)

type MigrateType byte

const (
	TypeUp   MigrateType = 1
	TypeDown MigrateType = 2
)

func Migrate(ctx context.Context, t MigrateType) {
	if err := MigrateErr(ctx, t); err != nil {
		debug.Erro("migrate error: %s", err)
	}
}

func MigrateErr(ctx context.Context, t MigrateType) error {
	if err := check(ctx); err != nil {
		return fmt.Errorf("create migrate table error: %w", err)
	}

	sort.Sort(mig)
	debug.Info("migrate begin...")
	beginTime := time.Now().UnixMicro()
	for _, key := range mig.Keys() {
		mi := mig.Get(key)
		m := newMigrateTable()
		err := db.Model(m).Where("migrate_id", "=", mi.Id()).First(ctx)
		if err != nil {
			debug.Erro("fecth migrate error: %s", err)
			return err
		}

		switch t {
		case TypeUp:
			if !m.Empty() {
				continue
			}

			debug.Info("migrate upgrade[%s] begin...", mi.Name())
			defer debug.Info("migrate upgrade[%s] end.", mi.Name())
			if err := mi.Up(ctx); err != nil {
				debug.Erro("migrate upgrade error: %s", err)
				return err
			}
			if err := CreateErr(ctx, mi); err != nil {
				return err
			}
			debug.Info("migrate upgrade[%s] success.", mi.Name())
		case TypeDown:
			if m.Empty() {
				continue
			}

			debug.Info("migrate downgrade[%s] begin...", mi.Name())
			defer debug.Info("migrate downgrade[%s] end.", mi.Name())
			if err := mi.Down(ctx); err != nil {
				debug.Erro("migrate downgrade error: %s", err)
				return err
			}

			if err := m.Delete(ctx); err != nil {
				debug.Erro("migrate downgrade error: %s", err)
				return err
			}
			debug.Info("migrate downgrade[%s] success.", mi.Name())
		}
	}
	debug.Info("migrate end. time used: %.3fms", float64(time.Now().UnixMicro()-beginTime)*0.001)
	return nil
}

func Has(ctx context.Context, id uint64) (bool, error) {
	if err := check(ctx); err != nil {
		return false, err
	}

	return db.Model(newMigrateTable()).Where("migrate_id", "=", id).Exist(ctx)
}

func Create(ctx context.Context, mi migplug.MigrateInterface) {
	if err := CreateErr(ctx, mi); err != nil {
		debug.Erro("create migrator[%s] error: %s", mi.Name(), err)
	}
}

func CreateErr(ctx context.Context, mi migplug.MigrateInterface) error {
	m := newMigrateTable()
	err := db.Model(m).Where("migrate_id", "=", mi.Id()).First(ctx)
	if err != nil {
		debug.Erro("create migrator error: %s", err)
		return err
	}

	if !m.Empty() {
		debug.Erro("migrator[%s] is created", mi.Name())
		return fmt.Errorf("migrator[%s] is created", mi.Name())
	}

	m.MigrateID = mi.Id()
	m.Name = mi.Name()
	m.Status = 0
	m.Version = mi.Version()
	m.CreateTime = time.Now().Format(time.DateTime)
	m.UpdateTime = m.CreateTime
	if err := m.Save(ctx); err != nil {
		debug.Erro("create migrator[%s]  error: %s", mi.Name(), err)
		return err
	}
	return nil
}

func check(ctx context.Context) error {
	ok, err := db.HasTable(ctx, migrateTableName)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	return db.Create(ctx, migrateTableName, func(table ksql.TableInterface) {
		table.AddInt("id").AutoIncrement().Comment("主键").Unsigned()
		table.AddBigInt("migrate_id").Comment("迁移ID").Unsigned().Default("0")
		table.AddString("name", 255).Comment("迁移文件").Default("")
		table.AddTinyInt("status").Comment("状态 0 - 已迁移 1 - 未迁移").Default("1")
		table.AddString("version", 15).Comment("版本").Default("v1")
		table.AddTimestamp("create_time").Default(ksql.CURRENT_TIMESTAMP).Comment("创建时间")
		table.AddTimestamp("update_time").Default(ksql.CURRENT_TIMESTAMP_ON_UPDATE_CURRENT_TIMESTAMP).Comment("创建时间")
		table.AddPrimary("id").Engine("InnoDB").Charset("utf8mb4").Collate("utf8mb4_0900_ai_ci")
		table.AddUnique("idx_migrate_id", "migrate_id")
	})
}
