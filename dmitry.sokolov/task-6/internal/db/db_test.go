package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/dmitrys6/task-6/internal/db"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowFailed   = errors.New("row iteration failed")
)

type dbTestCase struct {
	name        string
	setupMock   func(mock sqlmock.Sqlmock)
	expected    []string
	expectedErr error
	wantAnyErr  bool
}

func TestDBServiceGetNames(t *testing.T) {
	t.Parallel()

	testCases := []dbTestCase{
		{
			name: "success with multiple names",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Alex")
				mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
			},
			expected:    []string{"Ivan", "Alex"},
			expectedErr: nil,
			wantAnyErr:  false,
		},
		{
			name: "success with empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"})
				mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
			},
			expected:    nil,
			expectedErr: nil,
			wantAnyErr:  false,
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT name FROM users").WillReturnError(errQueryFailed)
			},
			expected:    nil,
			expectedErr: errQueryFailed,
			wantAnyErr:  true,
		},
		{
			name: "scan error on nil value",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
			},
			expected:    nil,
			expectedErr: nil,
			wantAnyErr:  true,
		},
		{
			name: "rows iteration error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Broken").
					RowError(1, errRowFailed)
				mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
			},
			expected:    nil,
			expectedErr: errRowFailed,
			wantAnyErr:  true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, sqlMock, err := sqlmock.New()
			require.NoError(t, err)

			t.Cleanup(func() {
				_ = mockDB.Close()
			})

			testCase.setupMock(sqlMock)

			service := db.New(mockDB)

			names, err := service.GetNames()
			if testCase.wantAnyErr {
				require.Error(t, err)
				require.Nil(t, names)

				if testCase.expectedErr != nil {
					require.ErrorIs(t, err, testCase.expectedErr)
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.expected, names)
			}

			require.NoError(t, sqlMock.ExpectationsWereMet())
		})
	}
}

func TestDBServiceGetUniqueNames(t *testing.T) {
	t.Parallel()

	testCases := []dbTestCase{
		{
			name: "success with unique names",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Anna")
				mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)
			},
			expected:    []string{"Ivan", "Anna"},
			expectedErr: nil,
			wantAnyErr:  false,
		},
		{
			name: "success with empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"})
				mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)
			},
			expected:    nil,
			expectedErr: nil,
			wantAnyErr:  false,
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnError(errQueryFailed)
			},
			expected:    nil,
			expectedErr: errQueryFailed,
			wantAnyErr:  true,
		},
		{
			name: "scan error on nil value",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)
			},
			expected:    nil,
			expectedErr: nil,
			wantAnyErr:  true,
		},
		{
			name: "rows iteration error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Broken").
					RowError(1, errRowFailed)
				mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)
			},
			expected:    nil,
			expectedErr: errRowFailed,
			wantAnyErr:  true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, sqlMock, err := sqlmock.New()
			require.NoError(t, err)

			t.Cleanup(func() {
				_ = mockDB.Close()
			})

			testCase.setupMock(sqlMock)

			service := db.New(mockDB)

			names, err := service.GetUniqueNames()
			if testCase.wantAnyErr {
				require.Error(t, err)
				require.Nil(t, names)

				if testCase.expectedErr != nil {
					require.ErrorIs(t, err, testCase.expectedErr)
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.expected, names)
			}

			require.NoError(t, sqlMock.ExpectationsWereMet())
		})
	}
}
