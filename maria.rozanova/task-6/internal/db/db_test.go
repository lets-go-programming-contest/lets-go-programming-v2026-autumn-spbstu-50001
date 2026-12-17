package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mrzls/lets-go-programming-v2026-autumn-spbstu-50001/maria.rozanova/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errConnection = errors.New("connection failed")
	errRead       = errors.New("read failed")
)

type namesMethod func(db.DBService) ([]string, error)

func TestGetNames(t *testing.T) {
	t.Parallel()
	checkNames(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()
	checkNames(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}

func checkNames(t *testing.T, query string, method namesMethod) {
	t.Helper()

	tests := []struct {
		name    string
		rows    *sqlmock.Rows
		dbError error
		want    []string
		wantErr bool
	}{
		{
			name: "names found",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Maria").AddRow("Anastasia").AddRow("Alina"),
			want: []string{"Maria", "Anastasia", "Alina"},
		},
		{
			name: "empty database",
			rows: sqlmock.NewRows([]string{"name"}),
			want: nil,
		},
		{
			name:    "database error",
			dbError: errConnection,
			wantErr: true,
		},
		{
			name:    "invalid row",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			wantErr: true,
		},
		{
			name: "iteration error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Maria").
				RowError(0, errRead),
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer mockDB.Close()

			service := db.New(mockDB)

			expectation := mock.ExpectQuery(query)
			if test.dbError != nil {
				expectation.WillReturnError(test.dbError)
			} else {
				expectation.WillReturnRows(test.rows)
			}

			got, err := method(service)

			if test.wantErr {
				require.Error(t, err)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.want, got)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
