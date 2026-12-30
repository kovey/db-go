package sharding

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitWithEmptyConfig(t *testing.T) {
	assert.Error(t, Init(nil))
	assert.Error(t, Init([]db.Config{}))
}

func TestNodeBoundaries(t *testing.T) {
	assert.Equal(t, 0, node(1, 0))
	assert.Equal(t, node(3, 10), node(-7, 10))
	assert.GreaterOrEqual(t, node(-1, 10), 0)
	assert.Less(t, node(-1, 10), 10)
	assert.Equal(t, 0, node(struct{}{}, 10))
	assert.Equal(t, str2uint64(""), str2uint64(""))
	assert.NotEqual(t, str2uint64("abc"), str2uint64("acb"))
}

func TestTxErrMethodsNilWhenEmpty(t *testing.T) {
	assert.NotPanics(t, func() {
		e := &TxErr{}
		assert.Nil(t, e.Begin())
		assert.Nil(t, e.Call())
		assert.Nil(t, e.Rollback())
		assert.Nil(t, e.Commit())
		assert.NotEmpty(t, e.Error())
	})
}

func TestTransactionNilInterfaceAndRollbackNoPanic(t *testing.T) {
	testDb1, mock1, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	testDb2, mock2, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb1.Close()
	defer testDb2.Close()
	require.NoError(t, InitBy("mysql", []*sql.DB{testDb1, testDb2}))

	mock1.ExpectBegin()
	mock2.ExpectBegin()
	mock1.ExpectCommit()
	mock2.ExpectCommit()
	txErr := Transaction(context.Background(), []any{0, 1}, func(context.Context, ConnectionInterface) error {
		return nil
	})
	assert.True(t, txErr == nil, "success transaction must return nil interface")
	assert.NoError(t, mock1.ExpectationsWereMet())
	assert.NoError(t, mock2.ExpectationsWereMet())

	mock1.ExpectBegin()
	mock2.ExpectBegin()
	mock1.ExpectRollback()
	mock2.ExpectRollback()
	txErr = Transaction(context.Background(), []any{0, 1}, func(context.Context, ConnectionInterface) error {
		return assert.AnError
	})
	require.Error(t, txErr)
	tx := txErr.(*TxErr)
	require.Error(t, tx.Call())
	assert.Contains(t, tx.Call().Error(), assert.AnError.Error())
	assert.NoError(t, mock1.ExpectationsWereMet())
	assert.NoError(t, mock2.ExpectationsWereMet())
}

func TestTransactionPanicRollback(t *testing.T) {
	testDb1, mock1, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	testDb2, mock2, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb1.Close()
	defer testDb2.Close()
	require.NoError(t, InitBy("mysql", []*sql.DB{testDb1, testDb2}))

	mock1.ExpectBegin()
	mock2.ExpectBegin()
	mock1.ExpectRollback()
	mock2.ExpectRollback()
	func() {
		defer func() {
			require.Equal(t, "boom", recover())
		}()
		_ = Transaction(context.Background(), []any{0, 1}, func(context.Context, ConnectionInterface) error {
			panic("boom")
		})
	}()
	assert.NoError(t, mock1.ExpectationsWereMet())
	assert.NoError(t, mock2.ExpectationsWereMet())
}

func TestQueryRowByUsesPassedConn(t *testing.T) {
	testDb1, mock1, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	testDb2, mock2, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb1.Close()
	defer testDb2.Close()
	require.NoError(t, InitBy("mysql", []*sql.DB{testDb1, testDb2}))

	c1, err := db.Open(testDb1, "mysql")
	require.NoError(t, err)
	tm := newTestModel()
	tm.WithConn(c1)

	mock2.ExpectPrepare("SELECT `id`, `user_id`, `age`, `name` FROM `user_1` WHERE `id` = ?").
		ExpectQuery().WithArgs(1).
		WillReturnRows(sqlmock.NewRows(tm.Columns()).AddRow(1, 1, 19, "kovey1"))
	q := db.NewQuery().Table("user_1").Columns(tm.Columns()...).Where("id", "=", 1)
	err = QueryRowBy(1, context.Background(), database, q, tm)
	require.NoError(t, err)
	assert.Equal(t, "kovey1", tm.Name)
	assert.NoError(t, mock1.ExpectationsWereMet())
	assert.NoError(t, mock2.ExpectationsWereMet())
}

func TestShardingTableCreatesTables(t *testing.T) {
	testDb1, mock1, err := sqlmock.New()
	require.NoError(t, err)
	testDb2, mock2, err := sqlmock.New()
	require.NoError(t, err)
	defer testDb1.Close()
	defer testDb2.Close()
	require.NoError(t, InitBy("mysql", []*sql.DB{testDb1, testDb2}))

	mock1.ExpectPrepare("CREATE TABLE IF NOT EXISTS `t_0`").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 0))
	mock2.ExpectPrepare("CREATE TABLE IF NOT EXISTS `t_1`").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 0))
	calls := 0
	err = Table(context.Background(), "t", func(table ksql.TableInterface) {
		calls++
		table.AddInt("id")
	})
	require.NoError(t, err)
	assert.Equal(t, 2, calls)
	assert.NoError(t, mock1.ExpectationsWereMet())
	assert.NoError(t, mock2.ExpectationsWereMet())
}
