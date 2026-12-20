package db_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/seleznao/task-6/internal/db"
)

const (
	queryNames  = "SELECT name FROM users"
	queryUnique = "SELECT DISTINCT name FROM users"
)

var errExpected = errors.New("expected error")

type testCase struct {
	name     string
	rows     *sqlmock.Rows
	queryErr error
	want     []string
	wantErr  bool
	errIs    error
}

func testCases() []testCase {
	return []testCase{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Gena228"),
			want: []string{"Ivan", "Gena228"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
		},
		{
			name:     "query error",
			queryErr: errExpected,
			wantErr:  true,
			errIs:    errExpected,
		},
		{
			name:    "scan error",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			wantErr: true,
		},
		{
			name:    "rows error",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Gena228").RowError(1, errExpected),
			wantErr: true,
			errIs:   errExpected,
		},
	}
}

func TestDBService(t *testing.T) {
	methods := []struct {
		name  string
		query string
		call  func(db.DBService) ([]string, error)
	}{
		{name: "GetNames", query: queryNames, call: db.DBService.GetNames},
		{name: "GetUniqueNames", query: queryUnique, call: db.DBService.GetUniqueNames},
	}

	for _, method := range methods {
		for _, tc := range testCases() {
			t.Run(method.name+"/"+tc.name, func(t *testing.T) {
				mockDB, mock, err := sqlmock.New()
				if err != nil {
					t.Fatalf("sqlmock.New: %v", err)
				}

				defer mockDB.Close()

				expect := mock.ExpectQuery(method.query)
				if tc.queryErr != nil {
					expect.WillReturnError(tc.queryErr)
				} else {
					expect.WillReturnRows(tc.rows)
				}

				got, err := method.call(db.New(mockDB))

				if tc.wantErr {
					if err == nil {
						t.Fatal("expected error, got nil")
					}

					if tc.errIs != nil && !errors.Is(err, tc.errIs) {
						t.Fatalf("expected error %v, got %v", tc.errIs, err)
					}
				} else if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				if !slices.Equal(got, tc.want) {
					t.Fatalf("expected names %v, got %v", tc.want, got)
				}

				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatalf("unmet expectations: %v", err)
				}
			})
		}
	}
}
