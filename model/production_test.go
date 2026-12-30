package model

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModelUpdateZeroRowsAndUninitializedDelete(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := db.Open(testDb, "mysql")
	require.NoError(t, err)

	m := newTestmModel()
	m.WithConn(conn)
	mock.ExpectPrepare("SELECT `id`, `age`, `name`, `create_time`, `sex` FROM `user` WHERE `id` = ?").
		ExpectQuery().WithArgs(1).
		WillReturnRows(sqlmock.NewRows(m.Columns()).AddRow(1, 18, "kovey", "2025-04-03 11:11:11", 1))
	require.NoError(t, db.Model(m).Where("id", ksql.Eq, 1).First(context.Background()))

	m.Age = 19
	m.Name = "changed"
	mock.ExpectPrepare("UPDATE `user` SET `age` = ?, `name` = ? WHERE `id` = ?").
		ExpectExec().WithArgs(19, "changed", 1).
		WillReturnResult(sqlmock.NewResult(0, 0))
	assert.NoError(t, m.Save(context.Background()))

	uninitialized := newTestmModel()
	assert.ErrorIs(t, uninitialized.Delete(context.Background()), Err_Model_Not_Initialized)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestModelInsertUsesShardingTable(t *testing.T) {
	testDb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer testDb.Close()
	conn, err := db.Open(testDb, "mysql")
	require.NoError(t, err)

	m := newTestmModel()
	m.WithConn(conn)
	m.Sharding(ksql.Sharding_Day)
	table := fmt.Sprintf("user_%s", time.Now().Format(ksql.Day_Format))
	m.Age = 18
	m.Name = "kovey"
	m.CreateTime = "2025-04-03 11:11:11"
	mock.ExpectPrepare(fmt.Sprintf("INSERT INTO `%s` (`age`, `name`, `create_time`, `sex`) VALUES (?, ?, ?, ?)", table)).
		ExpectExec().WithArgs(18, "kovey", "2025-04-03 11:11:11", nil).
		WillReturnResult(sqlmock.NewResult(5, 1))
	require.NoError(t, m.Save(context.Background()))
	assert.Equal(t, 5, m.Id)
	assert.NoError(t, mock.ExpectationsWereMet())
}

type mismatchModel struct {
	*Model
	Id int
}

func (m *mismatchModel) Clone() ksql.RowInterface {
	return &mismatchModel{Model: NewModel("t", "id", Type_Int)}
}
func (m *mismatchModel) Columns() []string            { return []string{"id", "name"} }
func (m *mismatchModel) Values() []any                { return []any{&m.Id} }
func (m *mismatchModel) Save(context.Context) error   { return nil }
func (m *mismatchModel) Delete(context.Context) error { return nil }

type fakeScan struct{}

func (fakeScan) Scan(...any) error { return nil }

func TestModelScanLengthMismatch(t *testing.T) {
	m := &mismatchModel{Model: NewModel("t", "id", Type_Int)}
	err := m.Scan(fakeScan{}, m)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "mismatch")
}
