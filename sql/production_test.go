package sql

import (
	"strings"
	"testing"

	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/express"
	"github.com/stretchr/testify/assert"
)

func TestQueryCloneDeepAfterPrepare(t *testing.T) {
	q := NewQuery().Table("user").As("u").Columns("u.id").Distinct()
	q.Sharding(ksql.Sharding_Day)
	q.Join("profile").As("p").On("p.user_id", "=", "u.id")
	q.Where("u.id", ksql.Eq, 1)
	original := q.Prepare()
	assert.Contains(t, original, "INNER JOIN `profile` AS `p`")
	assert.NotContains(t, original, "`u`.`status`")

	clone := q.Clone()
	clone.Where("u.status", ksql.Eq, 2)
	clone.Limit(5)
	assert.Equal(t, ksql.Sharding_Day, clone.GetSharding())
	cloned := clone.Prepare()
	assert.Contains(t, cloned, "SELECT DISTINCT `u`.`id`")
	assert.Contains(t, cloned, "INNER JOIN `profile` AS `p`")
	assert.Contains(t, cloned, "`u`.`status` = ?")
	assert.Contains(t, cloned, "LIMIT ?")
	assert.Equal(t, original, q.Prepare())
	assert.Equal(t, []any{1}, q.Binds())
	assert.Equal(t, []any{1, 2, 5}, clone.Binds())
}

func TestQueryClearAndNotifyRow(t *testing.T) {
	q := NewQuery().Table("user").Columns("id").Where("id", ksql.Eq, 1).Order("id").Limit(1)
	q.ClearOrder()
	q.ClearLimit()
	assert.Equal(t, "SELECT `id` FROM `user` WHERE `id` = ?", q.Prepare())
	assert.False(t, q.HasGroup())
	assert.False(t, q.IsDistinct())
}

func TestWhereEmptyInAndNewOps(t *testing.T) {
	w := NewWhere()
	w.In("id", []any{})
	assert.Equal(t, "WHERE 0 = 1", buildString(w.Build))
	assert.Empty(t, w.Binds())

	w = NewWhere()
	w.NotIn("id", nil)
	assert.Equal(t, "WHERE 1 = 1", buildString(w.Build))
	assert.Empty(t, w.Binds())

	q := NewQuery().Table("t").Columns("id").
		Where("name", ksql.NotLike, "a%").
		Where("code", ksql.Regexp, "^a").
		Where("status", ksql.NotEq, 1)
	sqlStr := q.Prepare()
	assert.Contains(t, sqlStr, "`name` NOT LIKE ?")
	assert.Contains(t, sqlStr, "`code` REGEXP ?")
	assert.Contains(t, sqlStr, "`status` != ?")
	assert.Equal(t, []any{"a%", "^a", 1}, q.Binds())
}

func buildString(build func(*strings.Builder)) string {
	var b strings.Builder
	build(&b)
	return b.String()
}

func TestWhereCloneIsolation(t *testing.T) {
	w := NewWhere().Where("a", ksql.Eq, 1)
	clone := w.Clone()
	clone.Where("b", ksql.Eq, 2)
	assert.Equal(t, "WHERE `a` = ?", buildString(w.Build))
	assert.Equal(t, "WHERE `a` = ? AND `b` = ?", buildString(clone.Build))
	assert.Equal(t, []any{1}, w.Binds())
	assert.Equal(t, []any{1, 2}, clone.Binds())

	h := NewHaving().Having("a", ksql.Gt, 1)
	h2 := h.Clone()
	h2.Having("b", ksql.Gt, 2)
	assert.NotContains(t, buildString(h.Build), "`b`")
	assert.Contains(t, buildString(h2.Build), "`b`")
	assert.Equal(t, []any{1}, h.Binds())
	assert.Equal(t, []any{1, 2}, h2.Binds())
}

func TestInsertPartitionsAsAndDuplicateKeyBinds(t *testing.T) {
	ins := NewInsert().Table("user").Partitions("p0", "p1").
		Add("name", "alice").Add("age", 18).
		As("new", "n_name", "n_age").
		OnDuplicateKeyUpdate("name", "bob")
	sqlStr := ins.Prepare()
	assert.Contains(t, sqlStr, "INSERT INTO `user` PARTITION (`p0`, `p1`)")
	assert.Contains(t, sqlStr, "AS `new` (`n_name`, `n_age`)")
	assert.Contains(t, sqlStr, "ON DUPLICATE KEY UPDATE `name` = ?")
	assert.Equal(t, []any{"alice", 18, "bob"}, ins.Binds())
}

func TestInsertAsWithoutColumns(t *testing.T) {
	ins := NewInsert().Table("user").Add("name", "alice").As("new")
	assert.Contains(t, ins.Prepare(), "AS `new`")
	assert.NotContains(t, ins.Prepare(), "`new` (")
}

func TestUpdateMultiJoinAndDeleteMultiBaseTable(t *testing.T) {
	up := NewUpdateMulti()
	up.Table("user").Set("name", "alice").Join("profile").On("profile.user_id", "=", "user.id")
	assert.Contains(t, up.Prepare(), "INNER JOIN `profile` ON (`profile`.`user_id` = `user`.`id`)")

	dm := NewDeleteMulti().Table("user").TableAs("user_ext", "ue")
	dm.Join("game").As("g").On("g.user_id", "=", "user.id")
	dm.Where(NewWhere().Where("user.id", ksql.Eq, 1))
	sqlStr := dm.Prepare()
	assert.Contains(t, sqlStr, "DELETE `user`, `user_ext` AS `ue` FROM `user` INNER JOIN `game` AS `g`")
	assert.Equal(t, []any{1}, dm.Binds())
}

func TestDeleteEmptyWhereDoesNotEmitDanglingWhere(t *testing.T) {
	del := NewDelete().Table("user").Where(NewWhere())
	assert.Equal(t, "DELETE FROM `user`", del.Prepare())
}

func TestTableBuilderAlterOptionsAndColumnAttr(t *testing.T) {
	ta := NewTable().Table("t")
	col := ta.AddInt("status").EngineAttribute("ea").SecondaryEngineAttribute("sea")
	assert.NotNil(t, col)
	sqlStr := ta.Prepare()
	assert.Contains(t, sqlStr, "ENGINE_ATTRIBUTE = 'ea'")
	assert.Contains(t, sqlStr, "SECONDARY_ENGINE_ATTRIBUTE = 'sea'")

	a := NewAlter().Table("t")
	a.DropColumnIfExists("c")
	a.AddDateTime("dt")
	a.AddTimestamp("ts")
	assert.Contains(t, a.Prepare(), "DROP COLUMN IF EXISTS `c`")
	assert.Contains(t, a.Prepare(), "`dt` DATETIME")
	assert.NotContains(t, a.Prepare(), "DATETIME(19)")
	assert.NotContains(t, a.Prepare(), "TIMESTAMP(19)")
}

func TestEngineFormatSkipsQuestionInStringAndEscapes(t *testing.T) {
	e := DefaultEngine()
	raw := Raw("SELECT '?' AS q, ? AS name FROM user WHERE id = ?", "a'b", 1)
	assert.Equal(t, "SELECT '?' AS q, 'a''b' AS name FROM user WHERE id = 1", e.FormatRaw(raw))
	raw2 := Raw("SELECT 1 -- ?\n, 2")
	assert.Equal(t, "SELECT 1 -- ?\n, 2", e.FormatRaw(raw2))
}

func TestRawValueSafety(t *testing.T) {
	assert.Equal(t, "'a''b'", RawValue("a'b"))
	assert.Equal(t, "NULL", RawValue(nil))
	assert.Equal(t, "'1'", RawValue([]byte("1")))
}

func TestExpressStatementTypes(t *testing.T) {
	cases := []struct {
		raw  string
		exec bool
		typ  ksql.SqlType
	}{
		{"TRUNCATE TABLE user", true, ksql.Sql_Type_Truncate},
		{"REPLACE INTO user VALUES (?)", true, ksql.Sql_Type_Replace},
		{"SET NAMES utf8mb4", true, ksql.Sql_Type_Set},
		{"CALL proc(?)", true, ksql.Sql_Type_Call},
		{"SHOW TABLES", false, ksql.Sql_Type_Query},
	}
	for _, tt := range cases {
		s := express.NewStatement(tt.raw, []any{1})
		assert.Equal(t, tt.exec, s.IsExec(), tt.raw)
		assert.Equal(t, tt.typ, s.Type(), tt.raw)
	}
}
