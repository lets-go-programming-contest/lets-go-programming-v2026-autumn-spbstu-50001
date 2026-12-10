package db_test

import (
	"database/sql"
	"testing"

	"github.com/Alehandro-de-bah/task-6/internal/db"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type testCaseDB struct {
	name        string
	rows        *sqlmock.Rows
	names       []string
	errExpected error
	wantErr     bool
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runNamesQueryTest(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runNamesQueryTest(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}

func runNamesQueryTest(t *testing.T, expectedQuery string, queryFn func(db.DBService) ([]string, error)) {
	t.Helper()

	testCases := []testCaseDB{
		{
			name:  "success",
			rows:  mockDBRows([]string{"Ivan", "Gena228"}),
			names: []string{"Ivan", "Gena228"},
		},
		{
			name: "no rows",
			rows: sqlmock.NewRows([]string{"name"}),
		},
		{
			name:        "query error",
			errExpected: sql.ErrConnDone,
			wantErr:     true,
		},
		{
			name:    "scan error",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			wantErr: true,
		},
		{
			name:        "rows iteration error",
			rows:        sqlmock.NewRows([]string{"name"}).AddRow("Ivan").RowError(0, sql.ErrNoRows),
			errExpected: sql.ErrNoRows,
			wantErr:     true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			dbService := db.New(mockDB)

			exp := mock.ExpectQuery(expectedQuery)
			if tc.rows != nil {
				exp.WillReturnRows(tc.rows)
			} else {
				exp.WillReturnError(tc.errExpected)
			}

			names, err := queryFn(dbService)

			if tc.wantErr {
				require.Error(t, err)

				if tc.errExpected != nil {
					require.ErrorIs(t, err, tc.errExpected)
				}

				require.Nil(t, names)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.names, names)
			}

			mock.ExpectClose()
			require.NoError(t, mockDB.Close())
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func mockDBRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}
