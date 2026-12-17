package db

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type namesMethod func(DBService) ([]string, error)

func TestGetNames(t *testing.T) {
	checkNames(t, "SELECT name FROM users", DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	checkNames(t, "SELECT DISTINCT name FROM users", DBService.GetUniqueNames)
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
			dbError: errors.New("connection failed"),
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
				RowError(0, errors.New("read failed")),
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer mockDB.Close()

			service := New(mockDB)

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
