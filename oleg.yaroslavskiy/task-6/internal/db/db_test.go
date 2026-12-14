package db_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"github.com/yarsoleg/task-6/internal/db"
)

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		expectedQuery string
		mockRows      *sqlmock.Rows
		mockErr       error
		expected      []string
		expectErr     bool
	}{
		{
			name:          "success",
			expectedQuery: "SELECT name FROM users",
			mockRows:      sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Gena228"),
			expected:      []string{"Ivan", "Gena228"},
		},
		{
			name:          "no rows",
			expectedQuery: "SELECT name FROM users",
			mockRows:      sqlmock.NewRows([]string{"name"}),
			expected:      nil,
		},
		{
			name:          "query error",
			expectedQuery: "SELECT name FROM users",
			mockErr:       sql.ErrConnDone,
			expectErr:     true,
		},
		{
			name:          "scan error",
			expectedQuery: "SELECT name FROM users",
			mockRows:      sqlmock.NewRows([]string{"name"}).AddRow(nil),
			expectErr:     true,
		},
		{
			name:          "rows iteration error",
			expectedQuery: "SELECT name FROM users",
			mockRows:      sqlmock.NewRows([]string{"name"}).AddRow("Ivan").RowError(0, sql.ErrNoRows),
			expectErr:     true,
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			dbService := db.New(mockDB)
			exp := mock.ExpectQuery(tc.expectedQuery)

			if tc.mockRows != nil {
				exp.WillReturnRows(tc.mockRows)
			} else {
				exp.WillReturnError(tc.mockErr)
			}

			actual, err := dbService.GetNames()

			if tc.expectErr {
				require.Error(t, err)
				require.Nil(t, actual)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, actual)
			}

			mock.ExpectClose()
			require.NoError(t, mockDB.Close())
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		expectedQuery string
		mockRows      *sqlmock.Rows
		mockErr       error
		expected      []string
		expectErr     bool
	}{
		{
			name:          "success",
			expectedQuery: "SELECT DISTINCT name FROM users",
			mockRows:      sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Gena228"),
			expected:      []string{"Ivan", "Gena228"},
		},
		{
			name:          "no rows",
			expectedQuery: "SELECT DISTINCT name FROM users",
			mockRows:      sqlmock.NewRows([]string{"name"}),
			expected:      nil,
		},
		{
			name:          "query error",
			expectedQuery: "SELECT DISTINCT name FROM users",
			mockErr:       sql.ErrConnDone,
			expectErr:     true,
		},
		{
			name:          "scan error",
			expectedQuery: "SELECT DISTINCT name FROM users",
			mockRows:      sqlmock.NewRows([]string{"name"}).AddRow(nil),
			expectErr:     true,
		},
		{
			name:          "rows iteration error",
			expectedQuery: "SELECT DISTINCT name FROM users",
			mockRows:      sqlmock.NewRows([]string{"name"}).AddRow("Ivan").RowError(0, sql.ErrNoRows),
			expectErr:     true,
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			dbService := db.New(mockDB)
			exp := mock.ExpectQuery(tc.expectedQuery)

			if tc.mockRows != nil {
				exp.WillReturnRows(tc.mockRows)
			} else {
				exp.WillReturnError(tc.mockErr)
			}

			actual, err := dbService.GetUniqueNames()

			if tc.expectErr {
				require.Error(t, err)
				require.Nil(t, actual)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, actual)
			}

			mock.ExpectClose()
			require.NoError(t, mockDB.Close())
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
