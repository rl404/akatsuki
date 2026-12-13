package sql_test

import (
	"context"
	"database/sql/driver"
	_errors "errors"
	"net/http"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/rl404/akatsuki/internal/domain/studio/entity"
	"github.com/rl404/akatsuki/internal/domain/studio/repository/sql"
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

func (suite *testSuite) TestBatchUpdate() {
	ctx := context.Background()

	tests := []struct {
		name          string
		data          []entity.Studio
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			data:          []entity.Studio{{Name: "action"}},
			query:         `INSERT INTO "studio" ("name","created_at","updated_at","deleted_at") VALUES ($1,$2,$3,$4) ON CONFLICT ("id") DO UPDATE SET "updated_at"=$5,"name"="excluded"."name","deleted_at"="excluded"."deleted_at" RETURNING "id"`,
			queryArgs:     []driver.Value{"action", sqlmock.AnyArg(), sqlmock.AnyArg(), nil, sqlmock.AnyArg()},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "ok",
			data:         []entity.Studio{{Name: "action"}},
			query:        `INSERT INTO "studio" ("name","created_at","updated_at","deleted_at") VALUES ($1,$2,$3,$4) ON CONFLICT ("id") DO UPDATE SET "updated_at"=$5,"name"="excluded"."name","deleted_at"="excluded"."deleted_at" RETURNING "id"`,
			queryArgs:    []driver.Value{"action", sqlmock.AnyArg(), sqlmock.AnyArg(), nil, sqlmock.AnyArg()},
			queryReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			expectedCode: http.StatusOK,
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

			code, err := suite.sql.BatchUpdate(ctx, test.data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestGetByIDs() {
	ctx := context.Background()

	tests := []struct {
		name          string
		ids           []int64
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  []*entity.Studio
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			ids:           []int64{1},
			query:         `SELECT * FROM "studio" WHERE id in ($1) AND "studio"."deleted_at" IS NULL`,
			queryArgs:     []driver.Value{int64(1)},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "ok",
			ids:          []int64{1},
			query:        `SELECT * FROM "studio" WHERE id in ($1) AND "studio"."deleted_at" IS NULL`,
			queryArgs:    []driver.Value{int64(1)},
			queryReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			expectedData: []*entity.Studio{{ID: 1}},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetByIDs(ctx, test.ids)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestGet() {
	ctx := context.Background()

	tests := []struct {
		name             string
		data             entity.GetRequest
		query            string
		queryArgs        []driver.Value
		queryReturn      []*sqlmock.Rows
		queryError       error
		countCalled      bool
		countQuery       string
		countQueryArgs   []driver.Value
		countQueryReturn []*sqlmock.Rows
		countQueryError  error
		expectedData     []*entity.Studio
		expectedTotal    int
		expectedCode     int
		expectedError    error
	}{
		{
			name: "error-select",
			data: entity.GetRequest{
				Name:  "action",
				Page:  1,
				Limit: 5,
			},
			query:         `SELECT g.id, g.name, count(*) as count, round(avg(nullif(a.mean, 0)),2) as mean, sum(a.member) as member FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE lower(g.name) like $1 GROUP BY g.id, g.name ORDER BY lower(g.name) asc LIMIT $2`,
			queryArgs:     []driver.Value{"%action%", 5},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name: "error-count",
			data: entity.GetRequest{
				Name:  "action",
				Page:  1,
				Limit: 5,
			},
			query:            `SELECT g.id, g.name, count(*) as count, round(avg(nullif(a.mean, 0)),2) as mean, sum(a.member) as member FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE lower(g.name) like $1 GROUP BY g.id, g.name ORDER BY lower(g.name) asc LIMIT $2`,
			queryArgs:        []driver.Value{"%action%", 5},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			countCalled:      true,
			countQuery:       `SELECT count(*) FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE lower(g.name) like $1 GROUP BY g.id, g.name`,
			countQueryArgs:   []driver.Value{"%action%"},
			countQueryReturn: []*sqlmock.Rows{},
			countQueryError:  errDummy,
			expectedCode:     http.StatusInternalServerError,
			expectedError:    errors.ErrInternalDB,
		},
		{
			name: "ok-sort-name-asc",
			data: entity.GetRequest{
				Name:  "action",
				Page:  1,
				Limit: 5,
			},
			query:            `SELECT g.id, g.name, count(*) as count, round(avg(nullif(a.mean, 0)),2) as mean, sum(a.member) as member FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE lower(g.name) like $1 GROUP BY g.id, g.name ORDER BY lower(g.name) asc LIMIT $2`,
			queryArgs:        []driver.Value{"%action%", 5},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			countCalled:      true,
			countQuery:       `SELECT count(*) FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE lower(g.name) like $1 GROUP BY g.id, g.name`,
			countQueryArgs:   []driver.Value{"%action%"},
			countQueryReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"count(*)"}).AddRow(1)},
			expectedData:     []*entity.Studio{{ID: 1}},
			expectedTotal:    1,
			expectedCode:     http.StatusOK,
		},
		{
			name: "ok-sort-mean-asc",
			data: entity.GetRequest{
				Name:  "action",
				Sort:  entity.SortMeanAsc,
				Page:  1,
				Limit: 5,
			},
			query:            `SELECT g.id, g.name, count(*) as count, round(avg(nullif(a.mean, 0)),2) as mean, sum(a.member) as member FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE lower(g.name) like $1 GROUP BY g.id, g.name ORDER BY avg(nullif(a.mean, 0)) = 0 nulls last, mean asc LIMIT $2`,
			queryArgs:        []driver.Value{"%action%", 5},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			countCalled:      true,
			countQuery:       `SELECT count(*) FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE lower(g.name) like $1 GROUP BY g.id, g.name`,
			countQueryArgs:   []driver.Value{"%action%"},
			countQueryReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"count(*)"}).AddRow(1)},
			expectedData:     []*entity.Studio{{ID: 1}},
			expectedTotal:    1,
			expectedCode:     http.StatusOK,
		},
		{
			name: "ok-sort-member-asc",
			data: entity.GetRequest{
				Name:  "action",
				Sort:  entity.SortMemberAsc,
				Page:  1,
				Limit: 5,
			},
			query:            `SELECT g.id, g.name, count(*) as count, round(avg(nullif(a.mean, 0)),2) as mean, sum(a.member) as member FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE lower(g.name) like $1 GROUP BY g.id, g.name ORDER BY sum(a.member) = 0 nulls last, member asc LIMIT $2`,
			queryArgs:        []driver.Value{"%action%", 5},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			countCalled:      true,
			countQuery:       `SELECT count(*) FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE lower(g.name) like $1 GROUP BY g.id, g.name`,
			countQueryArgs:   []driver.Value{"%action%"},
			countQueryReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"count(*)"}).AddRow(1)},
			expectedData:     []*entity.Studio{{ID: 1}},
			expectedTotal:    1,
			expectedCode:     http.StatusOK,
		},
		{
			name: "ok-sort-count-desc",
			data: entity.GetRequest{
				Name:  "action",
				Sort:  entity.SortCountDesc,
				Page:  1,
				Limit: 5,
			},
			query:            `SELECT g.id, g.name, count(*) as count, round(avg(nullif(a.mean, 0)),2) as mean, sum(a.member) as member FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE lower(g.name) like $1 GROUP BY g.id, g.name ORDER BY count desc LIMIT $2`,
			queryArgs:        []driver.Value{"%action%", 5},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			countCalled:      true,
			countQuery:       `SELECT count(*) FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE lower(g.name) like $1 GROUP BY g.id, g.name`,
			countQueryArgs:   []driver.Value{"%action%"},
			countQueryReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"count(*)"}).AddRow(1)},
			expectedData:     []*entity.Studio{{ID: 1}},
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

func (suite *testSuite) TestGetByID() {
	ctx := context.Background()

	tests := []struct {
		name          string
		id            int64
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  *entity.Studio
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error-not-found",
			id:            1,
			query:         `SELECT g.id, g.name, count(*) as count, round(avg(nullif(a.mean, 0)),2) as mean, sum(a.member) as member FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE g.id = $1 GROUP BY g.id, g.name ORDER BY "g"."id" LIMIT $2`,
			queryArgs:     []driver.Value{int64(1), 1},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    gorm.ErrRecordNotFound,
			expectedCode:  http.StatusNotFound,
			expectedError: errors.ErrInvalidStudioID,
		},
		{
			name:          "error-internal",
			id:            1,
			query:         `SELECT g.id, g.name, count(*) as count, round(avg(nullif(a.mean, 0)),2) as mean, sum(a.member) as member FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE g.id = $1 GROUP BY g.id, g.name ORDER BY "g"."id" LIMIT $2`,
			queryArgs:     []driver.Value{int64(1), 1},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:         "error-ok",
			id:           1,
			query:        `SELECT g.id, g.name, count(*) as count, round(avg(nullif(a.mean, 0)),2) as mean, sum(a.member) as member FROM studio as g left join anime_studio ag on ag.studio_id = g.id left join anime a on a.id = ag.anime_id WHERE g.id = $1 GROUP BY g.id, g.name ORDER BY "g"."id" LIMIT $2`,
			queryArgs:    []driver.Value{int64(1), 1},
			queryReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(int64(1))},
			expectedData: &entity.Studio{ID: 1},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetByID(ctx, test.id)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestGetHistories() {
	ctx := context.Background()

	tests := []struct {
		name          string
		data          entity.GetHistoriesRequest
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  []entity.History
		expectedCode  int
		expectedError error
	}{
		{
			name: "error",
			data: entity.GetHistoriesRequest{
				StudioID:  1,
				StartYear: 2020,
				EndYear:   2021,
				Group:     entity.Yearly,
			},
			query:         `SELECT round(avg(a.mean),2) as mean,floor(avg(nullif(a.rank, 0))) as rank,floor(avg(nullif(a.popularity, 0))) as popularity,sum(a.member) as member,sum(a.voter) as voter,count(*) as count,a.start_year as year FROM anime_studio as ans join anime a on a.id = ans.anime_id WHERE ans.studio_id = $1 AND a.start_year >= $2 AND a.start_year <= $3 GROUP BY "a"."start_year" ORDER BY a.start_year asc`,
			queryArgs:     []driver.Value{int64(1), 2020, 2021},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name: "ok-yearly",
			data: entity.GetHistoriesRequest{
				StudioID:  1,
				StartYear: 2020,
				EndYear:   2021,
				Group:     entity.Yearly,
			},
			query:        `SELECT round(avg(a.mean),2) as mean,floor(avg(nullif(a.rank, 0))) as rank,floor(avg(nullif(a.popularity, 0))) as popularity,sum(a.member) as member,sum(a.voter) as voter,count(*) as count,a.start_year as year FROM anime_studio as ans join anime a on a.id = ans.anime_id WHERE ans.studio_id = $1 AND a.start_year >= $2 AND a.start_year <= $3 GROUP BY "a"."start_year" ORDER BY a.start_year asc`,
			queryArgs:    []driver.Value{int64(1), 2020, 2021},
			queryReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"rank"}).AddRow(1)},
			expectedData: []entity.History{{Rank: 1}},
			expectedCode: http.StatusOK,
		},
		{
			name: "ok-monthly",
			data: entity.GetHistoriesRequest{
				StudioID:  1,
				StartYear: 2020,
				EndYear:   2021,
				Group:     entity.Monthly,
			},
			query:        `SELECT round(avg(a.mean),2) as mean,floor(avg(nullif(a.rank, 0))) as rank,floor(avg(nullif(a.popularity, 0))) as popularity,sum(a.member) as member,sum(a.voter) as voter,count(*) as count,a.start_year as year, a.start_month as month FROM anime_studio as ans join anime a on a.id = ans.anime_id WHERE ans.studio_id = $1 AND a.start_year >= $2 AND a.start_year <= $3 AND a.start_month != 0 GROUP BY a.start_year, a.start_month ORDER BY a.start_year asc, a.start_month asc`,
			queryArgs:    []driver.Value{int64(1), 2020, 2021},
			queryReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"rank"}).AddRow(1)},
			expectedData: []entity.History{{Rank: 1}},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetHistories(ctx, test.data)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}
