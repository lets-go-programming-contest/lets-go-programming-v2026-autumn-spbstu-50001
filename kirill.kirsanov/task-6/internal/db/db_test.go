package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/kirillkirsanov2007/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errTestQuery = errors.New("query error")
	errTestRows  = errors.New("rows error")
)

func TestNew(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	service := db.New(database)

	require.NotNil(t, service.DB)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesSuccess(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				AddRow("Bob"),
		)

	service := db.New(database)

	names, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Alice", "Bob"}, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesQueryError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnError(errTestQuery)

	service := db.New(database)

	names, err := service.GetNames()

	require.Error(t, err)
	require.Nil(t, names)
	require.ErrorContains(t, err, "db query")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesScanError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).
				AddRow(nil),
		)

	service := db.New(database)

	names, err := service.GetNames()

	require.Error(t, err)
	require.Nil(t, names)
	require.ErrorContains(t, err, "rows scanning")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesRowsError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				RowError(0, errTestRows),
		)

	service := db.New(database)

	_, err = service.GetNames()

	require.Error(t, err)
	require.ErrorContains(t, err, "rows error")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesSuccess(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				AddRow("Bob"),
		)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Alice", "Bob"}, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesQueryError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnError(errTestQuery)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.Error(t, err)
	require.Nil(t, names)
	require.ErrorContains(t, err, "db query")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesScanError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).
				AddRow(nil),
		)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.Error(t, err)
	require.Nil(t, names)
	require.ErrorContains(t, err, "rows scanning")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesRowsError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer database.Close()

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				RowError(0, errTestRows),
		)

	service := db.New(database)

	_, err = service.GetUniqueNames()

	require.Error(t, err)
	require.ErrorContains(t, err, "rows error")
	require.NoError(t, mock.ExpectationsWereMet())
}
