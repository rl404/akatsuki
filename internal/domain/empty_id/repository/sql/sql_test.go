package sql_test

import (
	"context"
	"database/sql/driver"
	_errors "errors"
	"net/http"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/rl404/akatsuki/internal/domain/empty_id/repository/sql"
	"github.com/rl404/akatsuki/internal/errors"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var errDummy = _errors.New("dummy error")

type testSuite struct {
	suite.Suite
	db     *gorm.DB
	dbMock sqlmock.Sqlmock
	sql    *sql.SQL
}

func TestSQL(t *testing.T) {
	suite.Run(t, new(testSuite))
}

func (suite *testSuite) SetupSuite() {
	db, mock, err := sqlmock.New()
	suite.Require().Nil(err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	})
	suite.Require().Nil(err)

	suite.db, suite.dbMock = gormDB, mock
	suite.sql = sql.New(gormDB)
}

func (suite *testSuite) TearDownSuite() {
	suite.dbMock.ExpectClose()

	db, err := suite.db.DB()
	suite.Require().Nil(err)
	suite.Require().Nil(db.Close())
}

func (suite *testSuite) TestGet() {
	ctx := context.Background()

	tests := []struct {
		name          string
		id            int64
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  int64
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error-not-found",
			id:            1,
			query:         `SELECT * FROM "empty_id" WHERE anime_id = $1 ORDER BY "empty_id"."anime_id" LIMIT $2`,
			queryArgs:     []driver.Value{int64(1), 1},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    gorm.ErrRecordNotFound,
			expectedData:  0,
			expectedCode:  http.StatusNotFound,
			expectedError: errors.ErrAnimeNotFound,
		},
		{
			name:          "error-internal",
			id:            1,
			query:         `SELECT * FROM "empty_id" WHERE anime_id = $1 ORDER BY "empty_id"."anime_id" LIMIT $2`,
			queryArgs:     []driver.Value{int64(1), 1},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  0,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "ok",
			id:           1,
			query:        `SELECT * FROM "empty_id" WHERE anime_id = $1 ORDER BY "empty_id"."anime_id" LIMIT $2`,
			queryArgs:    []driver.Value{int64(1), 1},
			queryReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"anime_id"}).AddRow(1)},
			expectedData: 1,
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.Get(ctx, test.id)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestCreate() {
	ctx := context.Background()

	tests := []struct {
		name          string
		id            int64
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			id:            1,
			query:         `INSERT INTO "empty_id" ("created_at","anime_id") VALUES ($1,$2) RETURNING "anime_id"`,
			queryArgs:     []driver.Value{sqlmock.AnyArg(), int64(1)},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "ok",
			id:           1,
			query:        `INSERT INTO "empty_id" ("created_at","anime_id") VALUES ($1,$2) RETURNING "anime_id"`,
			queryArgs:    []driver.Value{sqlmock.AnyArg(), int64(1)},
			queryReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"anime_id"}).AddRow(1)},
			expectedCode: http.StatusCreated,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectBegin()

			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			if test.expectedError != nil {
				suite.dbMock.ExpectRollback()
			} else {
				suite.dbMock.ExpectCommit()
			}

			code, err := suite.sql.Create(ctx, test.id)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestDelete() {
	ctx := context.Background()

	tests := []struct {
		name          string
		id            int64
		query         string
		queryArgs     []driver.Value
		queryResult   driver.Result
		queryError    error
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			id:            1,
			query:         `DELETE FROM "empty_id" WHERE anime_id = $1`,
			queryArgs:     []driver.Value{int64(1)},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "ok",
			id:           1,
			query:        `DELETE FROM "empty_id" WHERE anime_id = $1`,
			queryArgs:    []driver.Value{int64(1)},
			queryResult:  sqlmock.NewResult(0, 1),
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectBegin()

			suite.dbMock.ExpectExec(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnResult(test.queryResult).
				WillReturnError(test.queryError)

			if test.expectedError != nil {
				suite.dbMock.ExpectRollback()
			} else {
				suite.dbMock.ExpectCommit()
			}

			code, err := suite.sql.Delete(ctx, test.id)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestGetIDs() {
	ctx := context.Background()

	tests := []struct {
		name          string
		query         string
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  []int64
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			query:         `SELECT "anime_id" FROM "empty_id"`,
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "ok",
			query:        `SELECT "anime_id" FROM "empty_id"`,
			queryReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"anime_id"}).AddRow(1)},
			expectedData: []int64{1},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetIDs(ctx)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}
