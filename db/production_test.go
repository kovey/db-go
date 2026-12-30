package db

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	ksql "github.com/kovey/db-go/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUninitializedHelpersSafe(t *testing.T) {
	dbMu.Lock()
	old := database
	database = nil
	dbMu.Unlock()
	defer func() {
		dbMu.Lock()
		database = old
		dbMu.Unlock()
	}()

	ctx := context.Background()
	_, err := Insert(ctx, "user", NewData().Set("name", "a"))
	assert.ErrorIs(t, err, Err_Database_Not_Initialized)
	_, err = Update(ctx, "user", NewData().Set("name", "a"), NewWhere().Where("id", ksql.Eq, 1))
	assert.ErrorIs(t, err, Err_Database_Not_Initialized)
	_, err = Delete(ctx, "user", NewWhere().Where("id", ksql.Eq, 1))
	assert.ErrorIs(t, err, Err_Database_Not_Initialized)
	_, err = Exec(ctx, NewDelete().Table("user"))
	assert.ErrorIs(t, err, Err_Database_Not_Initialized)
	assert.ErrorIs(t, Query(ctx, NewQuery().Table("user"), &[]*test_user{}), Err_Database_Not_Initialized)
	assert.ErrorIs(t, QueryRow(ctx, NewQuery().Table("user"), &test_user{}), Err_Database_Not_Initialized)
	assert.ErrorIs(t, Scan(ctx, NewQuery().Table("user"), new(int64)), Err_Database_Not_Initialized)
	assert.ErrorIs(t, TransactionBy(ctx, nil, func(context.Context, ksql.ConnectionInterface) error { return nil }), Err_Database_Not_Initialized)
	_, err = HasTable(ctx, "user")
	assert.ErrorIs(t, err, Err_Database_Not_Initialized)
	assert.Nil(t, Database())
}

func TestTransactionPanicRollback(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := Open(testDb, "mysql")
	require.NoError(t, err)

	mock.ExpectBegin()
	mock.ExpectRollback()

	func() {
		defer func() {
			r := recover()
			require.Equal(t, "boom", r)
		}()
		_ = conn.Transaction(context.Background(), func(context.Context, ksql.ConnectionInterface) error {
			panic("boom")
		})
	}()
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSavePointUnsupportedDriver(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := Open(testDb, "unknown")
	require.NoError(t, err)

	mock.ExpectBegin()
	mock.ExpectRollback()
	ctx := context.Background()
	require.NoError(t, conn.Begin(ctx, nil))
	err = conn.Begin(ctx, nil)
	assert.ErrorIs(t, err, Err_Un_Support_Save_Point)
	require.NoError(t, conn.Rollback(ctx))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestScanReturnsDriverError(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := Open(testDb, "mysql")
	require.NoError(t, err)

	boom := errors.New("boom")
	mock.ExpectPrepare("SELECT `id` FROM `user`").ExpectQuery().WillReturnError(boom)
	var id int64
	err = conn.Scan(context.Background(), NewQuery().Table("user").Columns("id"), &id)
	require.Error(t, err)
	assert.ErrorIs(t, err, boom)
	assert.NotEmpty(t, err.Error())
}

func TestQueryByChecksRowsErr(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := Open(testDb, "mysql")
	require.NoError(t, err)

	boom := errors.New("rows boom")
	rows := sqlmock.NewRows([]string{"id", "age", "name", "create_time", "balance"}).
		AddRow(1, 18, "a", "t", 1.0).
		RowError(0, boom)
	mock.ExpectPrepare("SELECT `id`, `age`, `name`, `create_time`, `balance` FROM `user` WHERE `age` = ?").
		ExpectQuery().WithArgs(18).WillReturnRows(rows)

	var users []*test_user
	err = QueryBy(context.Background(), conn, NewQuery().Table("user").
		Columns("id", "age", "name", "create_time", "balance").
		Where("age", ksql.Eq, 18), &users)
	require.Error(t, err)
	assert.ErrorIs(t, err, boom)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBuilderCountExistAndPagination(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := Open(testDb, "mysql")
	require.NoError(t, err)
	ctx := context.Background()

	mock.ExpectPrepare("SELECT COUNT(1) as count FROM `user` WHERE `age` = ?").
		ExpectQuery().WithArgs(20).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	var list []*test_user
	count, err := Rows(&list).WithConn(conn).Table("user").Columns("id", "age").Where("age", ksql.Eq, 20).Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, uint64(3), count)

	existSQL := "SELECT `id` FROM `user` WHERE `age` = ? LIMIT ?"
	mock.ExpectPrepare(existSQL).ExpectQuery().WithArgs(20, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectPrepare(existSQL).ExpectQuery().WithArgs(20, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	b := Rows(&list).WithConn(conn).Table("user").Columns("id").Where("age", ksql.Eq, 20)
	ok, err := b.Exist(ctx)
	require.NoError(t, err)
	assert.True(t, ok)
	ok, err = b.Exist(ctx)
	require.NoError(t, err)
	assert.False(t, ok)

	_, err = Rows(&list).WithConn(conn).Table("user").Pagination(ctx, 0, 10)
	assert.ErrorIs(t, err, Err_Invalid_Pagination)
	_, err = Rows(&list).WithConn(conn).Table("user").Pagination(ctx, 1, 0)
	assert.ErrorIs(t, err, Err_Invalid_Pagination)

	mock.ExpectPrepare("SELECT COUNT(1) as count FROM `user` WHERE `age` = ?").
		ExpectQuery().WithArgs(20).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	mock.ExpectPrepare("SELECT `id`, `age`, `name`, `create_time`, `balance` FROM `user` WHERE `age` = ? LIMIT ? OFFSET ?").
		ExpectQuery().WithArgs(20, 2, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "age", "name", "create_time", "balance"}).
			AddRow(1, 20, "a", "t", 1.0).AddRow(2, 20, "b", "t", 2.0))
	page, err := Rows(&list).WithConn(conn).Table("user").Columns("id", "age", "name", "create_time", "balance").Where("age", ksql.Eq, 20).Pagination(ctx, 1, 2)
	require.NoError(t, err)
	assert.Equal(t, uint64(3), page.TotalCount())
	assert.Equal(t, uint64(2), page.TotalPage())
	assert.Len(t, page.List(), 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBuilderAggregateWritesMatchedField(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := Open(testDb, "mysql")
	require.NoError(t, err)

	u := newTestUser()
	mock.ExpectPrepare("SELECT MAX(`age`) AS `age` FROM `user` WHERE `id` = ?").
		ExpectQuery().WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"age"}).AddRow(30))
	err = NewBuilder(u).WithConn(conn).Table("user").Where("id", ksql.Eq, 1).Max(context.Background(), "age")
	require.NoError(t, err)
	assert.Equal(t, 30, u.Age)

	mock.ExpectPrepare("SELECT MIN(`age`) AS `age` FROM `user` WHERE `id` = ?").
		ExpectQuery().WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"age"}).AddRow(18))
	err = NewBuilder(u).WithConn(conn).Table("user").Where("id", ksql.Eq, 1).Min(context.Background(), "age")
	require.NoError(t, err)
	assert.Equal(t, 18, u.Age)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDataEdgeCases(t *testing.T) {
	d := NewData()
	b := []byte("abc")
	d.Set("bin", b)
	assert.False(t, d.Changed("bin", []byte("abc")))
	assert.True(t, d.Changed("bin", []byte("abcd")))
	b[0] = 'x'
	assert.True(t, d.Changed("bin", b))

	var s sql.NullString
	d.Set("s", &s)
	s.Valid = true
	s.String = "x"
	assert.True(t, d.Changed("s", &s))

	tm := time.Now()
	d.Set("tm", &tm)
	same := tm
	assert.False(t, d.Changed("tm", &same))
	tm = tm.Add(time.Second)
	assert.True(t, d.Changed("tm", &tm))

	d.Set("nil", (*string)(nil))
	assert.False(t, d.Changed("nil", (*string)(nil)))
	d.Set("m", map[string]int{"a": 1})
	assert.False(t, d.Changed("m", map[string]int{"a": 1}))
	assert.True(t, d.Changed("m", map[string]int{"a": 2}))

	m := NewMap[string, int]()
	m.Set("a", 1)
	assert.Equal(t, 0, m.GetBy(-1))
	p := NewPageInfo([]*test_user{})
	p.Set(10, 0)
	assert.Equal(t, uint64(0), p.TotalPage())
}

func TestContextTraceAndIsolation(t *testing.T) {
	base := NewContext(context.Background()).WithTraceId("trace-1")
	derived, cancel := context.WithTimeout(base, time.Second)
	defer cancel()
	c := NewContext(derived)
	tracer, ok := c.(interface{ TraceId() string })
	require.True(t, ok)
	assert.Equal(t, "trace-1", tracer.TraceId())

	c1 := NewContext(base)
	c2 := NewContext(base)
	assert.NotSame(t, c1, c2)
	t1, _ := c1.(interface{ TraceId() string })
	t2, _ := c2.(interface{ TraceId() string })
	assert.Equal(t, "trace-1", t1.TraceId())
	assert.Equal(t, "trace-1", t2.TraceId())
}

func TestHasTableAndShowDDLEscaping(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := Open(testDb, "mysql")
	require.NoError(t, err)

	mock.ExpectPrepare("SHOW TABLES LIKE 'a''b'").ExpectQuery().
		WillReturnRows(sqlmock.NewRows([]string{"table"}).AddRow("a'b"))
	has, err := HasTableBy(context.Background(), conn, "a'b")
	require.NoError(t, err)
	assert.True(t, has)

	mock.ExpectPrepare("SHOW CREATE TABLE `a``b`").ExpectQuery().
		WillReturnRows(sqlmock.NewRows([]string{"Table", "Create Table"}).AddRow("a`b", "CREATE TABLE `a``b` (`id` int)"))
	ddl, err := ShowDDLBy(context.Background(), conn, "a`b")
	require.NoError(t, err)
	assert.Contains(t, ddl, "CREATE TABLE")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTableBuilderModeErrorsAndAlterOptions(t *testing.T) {
	ctx := context.Background()
	assert.ErrorIs(t, NewTable().Exec(ctx), Err_Un_Support_Operate)
	assert.Nil(t, NewTable().AddIndex("idx"))

	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := Open(testDb, "mysql")
	require.NoError(t, err)
	mock.ExpectPrepare("ALTER TABLE `t` ENGINE = InnoDB, CHARACTER SET = utf8mb4").
		ExpectExec().WillReturnResult(sqlmock.NewResult(0, 0))
	err = NewTable().Table("t").WithConn(conn).Alter().Engine("InnoDB").Charset("utf8mb4").Exec(ctx)
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBuilderCountDistinctAndGroupWrapSubquery(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := Open(testDb, "mysql")
	require.NoError(t, err)
	ctx := context.Background()
	var list []*test_user

	mock.ExpectPrepare("SELECT COUNT(1) as count FROM (SELECT DISTINCT `id` FROM `user` WHERE `age` = ?) AS `__kcount`").
		ExpectQuery().WithArgs(20).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	count, err := Rows(&list).WithConn(conn).Table("user").Columns("id").Distinct().
		Where("age", ksql.Eq, 20).Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, uint64(2), count)

	mock.ExpectPrepare("SELECT COUNT(1) as count FROM (SELECT `age` FROM `user` WHERE `age` = ? GROUP BY `age`) AS `__kcount`").
		ExpectQuery().WithArgs(20).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	count, err = Rows(&list).WithConn(conn).Table("user").Columns("age").Group("age").
		Where("age", ksql.Eq, 20).Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, uint64(1), count)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCloseResetsGlobal(t *testing.T) {
	testDb, mock, err := sqlmock.New()
	require.NoError(t, err)
	require.NoError(t, InitBy(testDb, "mysql"))
	assert.NotNil(t, Database())
	mock.ExpectClose()
	require.NoError(t, Close())
	assert.Nil(t, Database())
	_, err = Insert(context.Background(), "user", NewData())
	assert.ErrorIs(t, err, Err_Database_Not_Initialized)
}

func (t *test_user) Table() string                                 { return "user" }
func (t *test_user) PrimaryId() string                             { return "id" }
func (t *test_user) Empty() bool                                   { return false }
func (t *test_user) Save(context.Context) error                    { return nil }
func (t *test_user) Delete(context.Context) error                  { return nil }
func (t *test_user) OnUpdateBefore(ksql.ConnectionInterface) error { return nil }
func (t *test_user) OnUpdateAfter(ksql.ConnectionInterface) error  { return nil }
func (t *test_user) OnCreateBefore(ksql.ConnectionInterface) error { return nil }
func (t *test_user) OnCreateAfter(ksql.ConnectionInterface) error  { return nil }
func (t *test_user) OnDeleteBefore(ksql.ConnectionInterface) error { return nil }
func (t *test_user) OnDeleteAfter(ksql.ConnectionInterface) error  { return nil }

func exerciseTableBuilder(tb ksql.TableInterface) {
	_ = tb.AddDecimal("d", 10, 2)
	_ = tb.AddDouble("db", 10, 2)
	_ = tb.AddFloat("f", 10, 2)
	_ = tb.AddBinary("bin", 10)
	_ = tb.AddGeoMetry("geo")
	_ = tb.AddPolygon("poly")
	_ = tb.AddPoint("pt")
	_ = tb.AddLineString("ls")
	_ = tb.AddBlob("blob")
	_ = tb.AddText("txt")
	_ = tb.AddSet("st", []string{"a", "b"})
	_ = tb.AddEnum("en", []string{"a", "b"})
	_ = tb.AddDate("dt")
	_ = tb.AddDateTime("dtm")
	_ = tb.AddTimestamp("ts")
	_ = tb.AddSmallInt("si")
	_ = tb.AddTinyInt("ti")
	_ = tb.AddBigInt("bi")
	_ = tb.AddInt("i")
	_ = tb.AddString("s", 10)
	_ = tb.AddChar("c", 10)
	_ = tb.AddColumn("x", "BADTYPE", 0, 0)
	col := tb.AddColumn("allopts", "varchar", 20, 0)
	if col != nil {
		col.Nullable().NotNullable().Default("0").DefaultExpress("(1)").DefaultBit("1").
			Visible().Invisible().AutoIncrement().Unique().Primary().Index().
			Comment("c").Collate("utf8mb4_bin").Format(ksql.Column_Format_Dynamic).
			EngineAttribute("ea").SecondaryEngineAttribute("sea").
			Storage(ksql.Column_Storage_Memory).Unsigned().UseCurrent().UseCurrentOnUpdate()
		ref := col.Reference("other")
		ref.Column("id", 0, ksql.Order_Asc).Match(ksql.Reference_Match_Full).
			On(ksql.Reference_On_Opt_DELETE, ksql.Reference_Option_Cascade).Express("id + 1", ksql.Order_None)
		check := col.CheckConstraint()
		check.Constraint("chk").Check("x > 0").Enforced().NotEnforced()
	}
	idx := tb.AddIndex("idx_a")
	if idx != nil {
		idx.Column("allopts", 10, ksql.Order_Desc).Express("(x + 1)", ksql.Order_None).
			Type(ksql.Index_Type_Normal).SubType(ksql.Index_Sub_Type_Key).
			Algorithm(ksql.Index_Alg_BTree).BlockSize("10M").WithParser("p").
			Comment("idx").Visible().Invisible().EngineAttribute("ea").
			SecondaryEngineAttribute("sea").Constraint("sym").Foreign().Reference("other").Column("id", 0, ksql.Order_None)
	}
	_ = tb.AddUnique("uniq_a", "a")
	_ = tb.AddPrimary("i")
	_ = tb.DropColumn("drop_c")
	_ = tb.DropColumnIfExists("drop_c2")
	_ = tb.DropIndex("drop_i")
	_ = tb.ChangeColumn("old", "new", "int", 11, 0)
	_ = tb.Table("t").Engine("InnoDB").Charset("utf8mb4").Collate("utf8mb4_general_ci").
		Comment("table c").Like("src").IfNotExists()
	_ = tb.From(NewQuery().Table("src2"))
	_ = tb.Create()
	_ = tb.Alter()
}

func TestTableBuilderCoverage(t *testing.T) {
	assert.NotPanics(t, func() {
		exerciseTableBuilder(NewTableBuilder())
		exerciseTableBuilder(NewTableBuilder().Table("t").Create())
		exerciseTableBuilder(NewTableBuilder().Table("t").Alter())
	})
}

func TestRawAndHelperFunctionsWithMock(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := Open(testDb, "mysql")
	require.NoError(t, err)
	ctx := context.Background()

	mock.ExpectPrepare("INSERT INTO `t`").ExpectExec().WillReturnResult(sqlmock.NewResult(1, 1))
	id, err := InsertRawBy(ctx, conn, Raw("INSERT INTO `t` (`name`) VALUES (?)", "a"))
	require.NoError(t, err)
	assert.Equal(t, int64(1), id)

	mock.ExpectPrepare("UPDATE `t`").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 2))
	affected, err := UpdateRawBy(ctx, conn, Raw("UPDATE `t` SET `name` = ? WHERE `id` = ?", "b", 1))
	require.NoError(t, err)
	assert.Equal(t, int64(2), affected)

	mock.ExpectPrepare("DELETE FROM `t`").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
	affected, err = DeleteRawBy(ctx, conn, Raw("DELETE FROM `t` WHERE `id` = ?", 1))
	require.NoError(t, err)
	assert.Equal(t, int64(1), affected)

	mock.ExpectPrepare("SELECT `id`, `age`, `name`, `create_time`, `balance` FROM `t`").
		ExpectQuery().WillReturnRows(sqlmock.NewRows([]string{"id", "age", "name", "create_time", "balance"}).
		AddRow(1, 18, "a", "t", 1.0))
	var users []*test_user
	require.NoError(t, QueryRawBy(ctx, conn,
		Raw("SELECT `id`, `age`, `name`, `create_time`, `balance` FROM `t`"), &users))
	require.Len(t, users, 1)

	mock.ExpectPrepare("SELECT `id`, `age`, `name`, `create_time`, `balance` FROM `t` WHERE `id` = ?").
		ExpectQuery().WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "age", "name", "create_time", "balance"}).
			AddRow(1, 18, "a", "t", 1.0))
	u := newTestUser()
	require.NoError(t, QueryRowRawBy(ctx, conn,
		Raw("SELECT `id`, `age`, `name`, `create_time`, `balance` FROM `t` WHERE `id` = ?", 1), u))
	assert.Equal(t, "a", u.Name)

	mock.ExpectPrepare("SHOW COLUMNS FROM `t` LIKE 'c'").ExpectQuery().
		WillReturnRows(sqlmock.NewRows([]string{"field"}).AddRow("c"))
	has, err := HasColumnBy(ctx, conn, "t", "c")
	require.NoError(t, err)
	assert.True(t, has)

	mock.ExpectPrepare("SHOW INDEX FROM `t` WHERE Key_name = ?").ExpectQuery().WithArgs("idx").
		WillReturnRows(sqlmock.NewRows([]string{"key"}))
	has, err = HasIndexBy(ctx, conn, "t", "idx")
	require.NoError(t, err)
	assert.False(t, has)

	mock.ExpectPrepare("SET @a = 1").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 0))
	_, err = ExecRawBy(ctx, conn, Raw("SET @a = 1"))
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDBHelpersWithLocalConn(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := Open(testDb, "mysql")
	require.NoError(t, err)
	ctx := context.Background()

	mock.ExpectPrepare("UPDATE `t`").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
	affected, err := UpdateBy(ctx, conn, "t", NewData().Set("name", "b"),
		NewWhere().Where("id", ksql.Eq, 1))
	require.NoError(t, err)
	assert.Equal(t, int64(1), affected)

	mock.ExpectPrepare("DELETE FROM `t`").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
	affected, err = DeleteBy(ctx, conn, "t", NewWhere().Where("id", ksql.Eq, 1))
	require.NoError(t, err)
	assert.Equal(t, int64(1), affected)

	mock.ExpectPrepare("INSERT INTO `t`").ExpectExec().WillReturnResult(sqlmock.NewResult(1, 1))
	q := NewQuery().Table("src").Columns("name")
	id, err := InsertFromBy(ctx, conn, "t", []string{"name"}, q)
	require.NoError(t, err)
	assert.Equal(t, int64(1), id)

	mock.ExpectPrepare("INSERT INTO `t`").ExpectExec().WillReturnResult(sqlmock.NewResult(2, 1))
	id, err = ExecBy(ctx, conn, NewInsert().Table("t").Add("name", "x"))
	require.NoError(t, err)
	assert.Equal(t, int64(2), id)

	mock.ExpectPrepare("SELECT `id`, `age`, `name`, `create_time`, `balance` FROM `user` WHERE `id` = ?").ExpectQuery().WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "age", "name", "create_time", "balance"}).AddRow(1, 18, "a", "t", 1.0))
	u := newTestUser()
	require.NoError(t, FindWith(ctx, conn, u, 1))
	assert.Equal(t, int64(1), u.Id)

	mock.ExpectPrepare("SELECT `id`, `age`, `name`, `create_time`, `balance` FROM `user` WHERE `id` = ?").ExpectQuery().WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "age", "name", "create_time", "balance"}).AddRow(1, 18, "a", "t", 1.0))
	require.NoError(t, FindByWith(ctx, conn, u, func(q ksql.QueryInterface) {
		q.Where("id", ksql.Eq, 1)
	}))

	mock.ExpectPrepare("DROP TABLE `tmp`").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 0))
	require.NoError(t, DropTableBy(ctx, conn, "tmp"))
	mock.ExpectPrepare("DROP TABLE IF EXISTS `tmp`").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 0))
	require.NoError(t, DropTableIfExistsBy(ctx, conn, "tmp"))

	mock.ExpectPrepare("DO UPDATE t SET x = 1").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 0))
	_, err = DoBy(ctx, conn, Raw("UPDATE t SET x = 1"))
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
