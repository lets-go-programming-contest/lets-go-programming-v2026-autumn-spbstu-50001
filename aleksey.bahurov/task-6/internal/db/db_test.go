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
	mockOnFunc  func(t *testing.T, exp *sqlmock.ExpectedQuery)
	names       []string
	errExpected error
	errContains string
}

func casesNames() []testCaseDB {
	return []testCaseDB{
		{
			name: "success",
			mockOnFunc: func(t *testing.T, exp *sqlmock.ExpectedQuery) {
				t.Helper()

				exp.WillReturnRows(helperRows(t, []string{"Ivan", "Gena228"}))
			},
			names:       []string{"Ivan", "Gena228"},
			errExpected: nil,
			errContains: "",
		},
		{
			name: "no rows",
			mockOnFunc: func(t *testing.T, exp *sqlmock.ExpectedQuery) {
				t.Helper()

				exp.WillReturnRows(helperRows(t, []string{}))
			},
			names:       []string{},
			errExpected: nil,
			errContains: "",
		},
		{
			name: "query error",
			mockOnFunc: func(_ *testing.T, exp *sqlmock.ExpectedQuery) {
				exp.WillReturnError(sql.ErrConnDone)
			},
			names:       []string{},
			errExpected: sql.ErrConnDone,
			errContains: "db query",
		},
		{
			name: "scan error",
			mockOnFunc: func(_ *testing.T, exp *sqlmock.ExpectedQuery) {
				exp.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))
			},
			names:       []string{},
			errExpected: nil,
			errContains: "rows scanning",
		},
		{
			name: "rows iteration error",
			mockOnFunc: func(_ *testing.T, exp *sqlmock.ExpectedQuery) {
				exp.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Ivan").RowError(0, sql.ErrNoRows))
			},
			names:       []string{},
			errExpected: sql.ErrNoRows,
			errContains: "rows error",
		},
	}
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

	for _, tc := range casesNames() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			dbService := db.New(mockDB)

			tc.mockOnFunc(t, mock.ExpectQuery(expectedQuery))

			names, err := queryFn(dbService)

			if tc.errContains != "" {
				require.ErrorContains(t, err, tc.errContains)

				if tc.errExpected != nil {
					require.ErrorIs(t, err, tc.errExpected)
				}

				require.Nil(t, names)
			} else {
				require.NoError(t, err)

				if len(tc.names) == 0 {
					require.Empty(t, names)
				} else {
					require.Equal(t, tc.names, names)
				}
			}

			mock.ExpectClose()
			require.NoError(t, mockDB.Close())
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func helperRows(t *testing.T, names []string) *sqlmock.Rows {
	t.Helper()

	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}
