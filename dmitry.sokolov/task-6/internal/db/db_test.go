package db_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/dmitrys6/task-6/internal/db"
)

const (
	querySelectNames       = "SELECT name FROM users"
	querySelectUniqueNames = "SELECT DISTINCT name FROM users"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowFailed   = errors.New("row iteration failed")
)

type dbTestCase struct {
	name              string
	setupMock         func(mock sqlmock.Sqlmock, query string)
	expected          []string
	expectedErr       error
	expectedErrSubstr string
}

func casesCommonDB() []dbTestCase {
	return []dbTestCase{
		{
			name: "success with empty result",
			setupMock: func(mock sqlmock.Sqlmock, query string) {
				rows := sqlmock.NewRows([]string{"name"})
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:          nil,
			expectedErr:       nil,
			expectedErrSubstr: "",
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock, query string) {
				mock.ExpectQuery(query).WillReturnError(errQueryFailed)
			},
			expected:          nil,
			expectedErr:       errQueryFailed,
			expectedErrSubstr: "",
		},
		{
			name: "scan error on nil value",
			setupMock: func(mock sqlmock.Sqlmock, query string) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:          nil,
			expectedErr:       nil,
			expectedErrSubstr: "rows scanning",
		},
		{
			name: "rows iteration error",
			setupMock: func(mock sqlmock.Sqlmock, query string) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Broken").
					RowError(1, errRowFailed)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:          nil,
			expectedErr:       errRowFailed,
			expectedErrSubstr: "",
		},
	}
}

func casesGetNames() []dbTestCase {
	return []dbTestCase{
		{
			name: "success with multiple names",
			setupMock: func(mock sqlmock.Sqlmock, query string) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Alex")
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:          []string{"Ivan", "Alex"},
			expectedErr:       nil,
			expectedErrSubstr: "",
		},
	}
}

func casesGetUniqueNames() []dbTestCase {
	return []dbTestCase{
		{
			name: "success with unique names",
			setupMock: func(mock sqlmock.Sqlmock, query string) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Anna")
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:          []string{"Ivan", "Anna"},
			expectedErr:       nil,
			expectedErrSubstr: "",
		},
	}
}

func helperRunDBTestCases(
	t *testing.T,
	query string,
	testCases []dbTestCase,
	action func(service db.DBService) ([]string, error),
) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, sqlMock, err := sqlmock.New()
			require.NoError(t, err)

			t.Cleanup(func() {
				_ = mockDB.Close()
			})

			testCase.setupMock(sqlMock, query)

			service := db.New(mockDB)

			names, err := action(service)

			switch {
			case testCase.expectedErr != nil:
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, names)
			case testCase.expectedErrSubstr != "":
				require.ErrorContains(t, err, testCase.expectedErrSubstr)
				require.Nil(t, names)
			default:
				require.NoError(t, err)
				require.Equal(t, testCase.expected, names)
			}

			require.NoError(t, sqlMock.ExpectationsWereMet())
		})
	}
}

func TestDBServiceGetNames(t *testing.T) {
	t.Parallel()

	allCases := slices.Concat(casesGetNames(), casesCommonDB())
	helperRunDBTestCases(t, querySelectNames, allCases, func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestDBServiceGetUniqueNames(t *testing.T) {
	t.Parallel()

	allCases := slices.Concat(casesGetUniqueNames(), casesCommonDB())
	helperRunDBTestCases(t, querySelectUniqueNames, allCases, func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}
