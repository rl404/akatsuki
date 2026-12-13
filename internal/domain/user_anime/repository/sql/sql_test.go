package sql_test

import (
	"context"
	"database/sql/driver"
	_errors "errors"
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/rl404/akatsuki/internal/domain/user_anime/entity"
	"github.com/rl404/akatsuki/internal/domain/user_anime/repository/sql"
	"github.com/rl404/akatsuki/internal/errors"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var errDummy = _errors.New("dummy error")

const age = 7

type testSuite struct {
	suite.Suite
	now    time.Time
	db     *gorm.DB
	dbMock sqlmock.Sqlmock
	sql    *sql.SQL
	age    time.Time
}

func TestSQL(t *testing.T) {
	suite.Run(t, new(testSuite))
}

func (suite *testSuite) SetupSuite() {
	suite.now = time.Now()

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
	suite.sql = sql.New(gormDB, age)

	suite.sql.TimeNow = func() time.Time {
		return suite.now
	}

	suite.age = suite.now.Add(-age * 24 * time.Hour)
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
		name             string
		data             entity.GetUserAnimeRequest
		query            string
		queryArgs        []driver.Value
		queryReturn      []*sqlmock.Rows
		queryError       error
		countCalled      bool
		countQuery       string
		countQueryArgs   []driver.Value
		countQueryReturn []*sqlmock.Rows
		countQueryError  error
		expectedData     []*entity.UserAnime
		expectedTotal    int
		expectedCode     int
		expectedError    error
	}{
		{
			name: "error-select",
			data: entity.GetUserAnimeRequest{
				Username: "rl404",
				Page:     1,
				Limit:    5,
			},
			query:         `SELECT * FROM "user_anime" WHERE username = $1 AND "user_anime"."deleted_at" IS NULL LIMIT $2`,
			queryArgs:     []driver.Value{"rl404", 5},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name: "error-count",
			data: entity.GetUserAnimeRequest{
				Username: "rl404",
				Page:     1,
				Limit:    5,
			},
			query:            `SELECT * FROM "user_anime" WHERE username = $1 AND "user_anime"."deleted_at" IS NULL LIMIT $2`,
			queryArgs:        []driver.Value{"rl404", 5},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			countCalled:      true,
			countQuery:       `SELECT count(*) FROM "user_anime" WHERE username = $1 AND "user_anime"."deleted_at" IS NULL`,
			countQueryArgs:   []driver.Value{"rl404"},
			countQueryReturn: []*sqlmock.Rows{},
			countQueryError:  errDummy,
			expectedCode:     http.StatusInternalServerError,
			expectedError:    errors.ErrInternalDB,
		},
		{
			name: "ok",
			data: entity.GetUserAnimeRequest{
				Username: "rl404",
				Page:     1,
				Limit:    5,
			},
			query:            `SELECT * FROM "user_anime" WHERE username = $1 AND "user_anime"."deleted_at" IS NULL LIMIT $2`,
			queryArgs:        []driver.Value{"rl404", 5},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			countCalled:      true,
			countQuery:       `SELECT count(*) FROM "user_anime" WHERE username = $1 AND "user_anime"."deleted_at" IS NULL`,
			countQueryArgs:   []driver.Value{"rl404"},
			countQueryReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"count(*)"}).AddRow(1)},
			expectedData:     []*entity.UserAnime{{ID: 1}},
			expectedTotal:    1,
			expectedCode:     http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			if test.countCalled {
				suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.countQuery)).
					WithArgs(test.countQueryArgs...).
					WillReturnRows(test.countQueryReturn...).
					WillReturnError(test.countQueryError)
			}

			data, total, code, err := suite.sql.Get(ctx, test.data)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedTotal, total)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestUpdate() {
	ctx := context.Background()

	tests := []struct {
		name              string
		data              entity.UserAnime
		query             string
		queryArgs         []driver.Value
		queryReturn       []*sqlmock.Rows
		queryError        error
		insertCalled      bool
		insertQuery       string
		insertQueryArgs   []driver.Value
		insertQueryResult driver.Result
		insertQueryError  error
		expectedCode      int
		expectedError     error
	}{
		{
			name: "error-select",
			data: entity.UserAnime{
				ID:       1,
				Username: "rl404",
				AnimeID:  2,
			},
			query:         `SELECT id, created_at FROM "user_anime" WHERE (username = $1 and anime_id = $2) AND "user_anime"."deleted_at" IS NULL ORDER BY "user_anime"."id" LIMIT $3`,
			queryArgs:     []driver.Value{"rl404", 2, 1},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name: "error-insert",
			data: entity.UserAnime{
				ID:       1,
				Username: "rl404",
				AnimeID:  2,
			},
			query:             `SELECT id, created_at FROM "user_anime" WHERE (username = $1 and anime_id = $2) AND "user_anime"."deleted_at" IS NULL ORDER BY "user_anime"."id" LIMIT $3`,
			queryArgs:         []driver.Value{"rl404", 2, 1},
			queryReturn:       []*sqlmock.Rows{sqlmock.NewRows([]string{"id", "created_at"}).AddRow(1, suite.now)},
			insertCalled:      true,
			insertQuery:       `UPDATE "user_anime" SET "username"=$1,"anime_id"=$2,"status"=$3,"score"=$4,"episode"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"priority"=$12,"is_rewatching"=$13,"rewatch_count"=$14,"rewatch_value"=$15,"tags"=$16,"comment"=$17,"created_at"=$18,"updated_at"=$19,"deleted_at"=$20 WHERE "user_anime"."deleted_at" IS NULL AND "id" = $21`,
			insertQueryArgs:   []driver.Value{"rl404", int64(2), "", 0, 0, 0, 0, 0, 0, 0, 0, "", false, 0, "", "null", "", suite.now, sqlmock.AnyArg(), nil, int64(1)},
			insertQueryResult: driver.ResultNoRows,
			insertQueryError:  errDummy,
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errors.ErrInternalDB,
		},
		{
			name: "ok",
			data: entity.UserAnime{
				ID:       1,
				Username: "rl404",
				AnimeID:  2,
			},
			query:             `SELECT id, created_at FROM "user_anime" WHERE (username = $1 and anime_id = $2) AND "user_anime"."deleted_at" IS NULL ORDER BY "user_anime"."id" LIMIT $3`,
			queryArgs:         []driver.Value{"rl404", 2, 1},
			queryReturn:       []*sqlmock.Rows{sqlmock.NewRows([]string{"id", "created_at"}).AddRow(1, suite.now)},
			insertCalled:      true,
			insertQuery:       `UPDATE "user_anime" SET "username"=$1,"anime_id"=$2,"status"=$3,"score"=$4,"episode"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"priority"=$12,"is_rewatching"=$13,"rewatch_count"=$14,"rewatch_value"=$15,"tags"=$16,"comment"=$17,"created_at"=$18,"updated_at"=$19,"deleted_at"=$20 WHERE "user_anime"."deleted_at" IS NULL AND "id" = $21`,
			insertQueryArgs:   []driver.Value{"rl404", int64(2), "", 0, 0, 0, 0, 0, 0, 0, 0, "", false, 0, "", "null", "", suite.now, sqlmock.AnyArg(), nil, int64(1)},
			insertQueryResult: sqlmock.NewResult(0, 1),
			expectedCode:      http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			if test.insertCalled {
				suite.dbMock.ExpectBegin()

				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.insertQuery)).
					WithArgs(test.insertQueryArgs...).
					WillReturnResult(test.insertQueryResult).
					WillReturnError(test.insertQueryError)

				if test.insertQueryError != nil {
					suite.dbMock.ExpectRollback()
				} else {
					suite.dbMock.ExpectCommit()
				}
			}

			code, err := suite.sql.Update(ctx, test.data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestIsOld() {
	ctx := context.Background()

	tests := []struct {
		name          string
		username      string
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  bool
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error-select",
			username:      "rl404",
			query:         `SELECT * FROM "user_anime" WHERE (username = $1 and updated_at >= $2) AND "user_anime"."deleted_at" IS NULL LIMIT $3`,
			queryArgs:     []driver.Value{"rl404", suite.age, 1},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  true,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "ok-old",
			username:     "rl404",
			query:        `SELECT * FROM "user_anime" WHERE (username = $1 and updated_at >= $2) AND "user_anime"."deleted_at" IS NULL LIMIT $3`,
			queryArgs:    []driver.Value{"rl404", suite.age, 1},
			queryReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"id"})},
			expectedData: true,
			expectedCode: http.StatusOK,
		},
		{
			name:         "ok-not-old",
			username:     "rl404",
			query:        `SELECT * FROM "user_anime" WHERE (username = $1 and updated_at >= $2) AND "user_anime"."deleted_at" IS NULL LIMIT $3`,
			queryArgs:    []driver.Value{"rl404", suite.age, 1},
			queryReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			expectedData: false,
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.IsOld(ctx, test.username)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestGetOldUsernames() {
	ctx := context.Background()

	tests := []struct {
		name          string
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  []string
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			query:         `SELECT distinct(username) FROM "user_anime" WHERE updated_at <= $1 AND "user_anime"."deleted_at" IS NULL`,
			queryArgs:     []driver.Value{suite.age},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "ok",
			query:        `SELECT distinct(username) FROM "user_anime" WHERE updated_at <= $1 AND "user_anime"."deleted_at" IS NULL`,
			queryArgs:    []driver.Value{suite.age},
			queryReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"username"}).AddRow("rl404")},
			expectedData: []string{"rl404"},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetOldUsernames(ctx)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestDeleteNotInList() {
	ctx := context.Background()

	tests := []struct {
		name          string
		username      string
		ids           []int64
		status        entity.Status
		query         string
		queryArgs     []driver.Value
		queryResult   driver.Result
		queryError    error
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			username:      "rl404",
			ids:           []int64{1},
			status:        entity.StatusCompleted,
			query:         `DELETE FROM "user_anime" WHERE (username = $1 and status = $2) AND anime_id not in ($3)`,
			queryArgs:     []driver.Value{"rl404", entity.StatusCompleted, 1},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "ok",
			username:     "rl404",
			ids:          []int64{1},
			status:       entity.StatusCompleted,
			query:        `DELETE FROM "user_anime" WHERE (username = $1 and status = $2) AND anime_id not in ($3)`,
			queryArgs:    []driver.Value{"rl404", entity.StatusCompleted, 1},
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

			if test.queryError != nil {
				suite.dbMock.ExpectRollback()
			} else {
				suite.dbMock.ExpectCommit()
			}

			code, err := suite.sql.DeleteNotInList(ctx, test.username, test.ids, test.status)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestDeleteByAnimeID() {
	ctx := context.Background()

	tests := []struct {
		name          string
		animeID       int64
		query         string
		queryArgs     []driver.Value
		queryResult   driver.Result
		queryError    error
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			animeID:       1,
			query:         `DELETE FROM "user_anime" WHERE anime_id = $1`,
			queryArgs:     []driver.Value{1},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "ok",
			animeID:      1,
			query:        `DELETE FROM "user_anime" WHERE anime_id = $1`,
			queryArgs:    []driver.Value{1},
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

			if test.queryError != nil {
				suite.dbMock.ExpectRollback()
			} else {
				suite.dbMock.ExpectCommit()
			}

			code, err := suite.sql.DeleteByAnimeID(ctx, test.animeID)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestDeleteByUsername() {
	ctx := context.Background()

	tests := []struct {
		name          string
		username      string
		query         string
		queryArgs     []driver.Value
		queryResult   driver.Result
		queryError    error
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			username:      "rl404",
			query:         `DELETE FROM "user_anime" WHERE username = $1`,
			queryArgs:     []driver.Value{"rl404"},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "ok",
			username:     "rl404",
			query:        `DELETE FROM "user_anime" WHERE username = $1`,
			queryArgs:    []driver.Value{"rl404"},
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

			if test.queryError != nil {
				suite.dbMock.ExpectRollback()
			} else {
				suite.dbMock.ExpectCommit()
			}

			code, err := suite.sql.DeleteByUsername(ctx, test.username)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}
