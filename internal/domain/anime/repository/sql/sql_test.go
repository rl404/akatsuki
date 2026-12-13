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
	"github.com/rl404/akatsuki/internal/domain/anime/entity"
	"github.com/rl404/akatsuki/internal/domain/anime/repository/sql"
	"github.com/rl404/akatsuki/internal/errors"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var errDummy = _errors.New("dummy error")

const finishedAge = 1
const releasingAge = 30
const notYetAge = 7

type testSuite struct {
	suite.Suite
	now          time.Time
	db           *gorm.DB
	dbMock       sqlmock.Sqlmock
	sql          *sql.SQL
	finishedAge  time.Time
	releasingAge time.Time
	notYetAge    time.Time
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
	suite.sql = sql.New(gormDB, finishedAge, releasingAge, notYetAge)

	suite.sql.TimeNow = func() time.Time {
		return suite.now
	}

	suite.finishedAge = suite.now.Add(-finishedAge * 24 * time.Hour)
	suite.releasingAge = suite.now.Add(-releasingAge * 24 * time.Hour)
	suite.notYetAge = suite.now.Add(-notYetAge * 24 * time.Hour)
}

func (suite *testSuite) TearDownSuite() {
	suite.dbMock.ExpectClose()

	db, err := suite.db.DB()
	suite.Require().Nil(err)
	suite.Require().Nil(db.Close())
}

func (suite *testSuite) TestGet() {
	ctx := context.Background()
	boolTrue := true

	tests := []struct {
		name             string
		param            entity.GetRequest
		query            string
		queryArgs        []driver.Value
		queryReturn      []*sqlmock.Rows
		queryError       error
		queryCountCalled bool
		queryCount       string
		queryCountArgs   []driver.Value
		queryCountReturn []*sqlmock.Rows
		queryCountError  error
		expectedData     []*entity.Anime
		expectedTotal    int
		expectedCode     int
		expectedError    error
	}{
		{
			name:          "err-select",
			param:         entity.GetRequest{},
			query:         `SELECT * FROM "anime" WHERE "anime"."deleted_at" IS NULL ORDER BY case when "rank" is null then 2 when "rank" = 0 then 1 else 0 end asc, "rank" asc LIMIT $1`,
			queryArgs:     []driver.Value{0},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  nil,
			expectedTotal: 0,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:             "err-count",
			param:            entity.GetRequest{Limit: 1},
			query:            `SELECT * FROM "anime" WHERE "anime"."deleted_at" IS NULL ORDER BY case when "rank" is null then 2 when "rank" = 0 then 1 else 0 end asc, "rank" asc LIMIT $1`,
			queryArgs:        []driver.Value{1},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:       nil,
			queryCountCalled: true,
			queryCount:       `SELECT count(*) FROM "anime" WHERE "anime"."deleted_at" IS NULL`,
			queryCountArgs:   []driver.Value{},
			queryCountReturn: nil,
			queryCountError:  errDummy,
			expectedData:     nil,
			expectedTotal:    0,
			expectedCode:     http.StatusInternalServerError,
			expectedError:    errors.ErrInternalDB,
		},
		{
			name: "ok-sort-rank-asc",
			param: entity.GetRequest{
				Title:           "title",
				NSFW:            &boolTrue,
				Type:            entity.TypeMovie,
				Status:          entity.StatusFinished,
				Season:          entity.SeasonFall,
				SeasonYear:      2024,
				StartMean:       1,
				EndMean:         2,
				StartAiringYear: 2000,
				EndAiringYear:   2001,
				GenreID:         3,
				StudioID:        4,
				Limit:           1,
			},
			query: `SELECT "anime"."id","anime"."title","anime"."title_synonym","anime"."title_english","anime"."title_japanese","anime"."picture","anime"."start_day","anime"."start_month","anime"."start_year","anime"."end_day","anime"."end_month","anime"."end_year","anime"."synopsis","anime"."nsfw","anime"."type","anime"."status","anime"."episode","anime"."episode_duration","anime"."season","anime"."season_year","anime"."broadcast_day","anime"."broadcast_time","anime"."source","anime"."rating","anime"."background","anime"."mean","anime"."rank","anime"."popularity","anime"."member","anime"."voter","anime"."user_watching","anime"."user_completed","anime"."user_on_hold","anime"."user_dropped","anime"."user_planned","anime"."created_at","anime"."updated_at","anime"."deleted_at" FROM "anime" join (SELECT "anime_id" FROM "anime_genre" WHERE genre_id = $1) ag on ag.anime_id = id join (SELECT "anime_id" FROM "anime_studio" WHERE studio_id = $2) ast on ast.anime_id = id WHERE (lower(title) like lower($3) or lower(title_synonym) like lower($4) or lower(title_english) like lower($5) or lower(title_japanese) like lower($6)) AND nsfw = $7 AND type = $8 AND status = $9 AND season = $10 AND season_year = $11 AND mean >= $12 AND mean <= $13 AND start_year >= $14 AND start_year <= $15 AND "anime"."deleted_at" IS NULL ORDER BY case when "rank" is null then 2 when "rank" = 0 then 1 else 0 end asc, "rank" asc LIMIT $16`,
			queryArgs: []driver.Value{
				3,
				4,
				"%title%",
				"%title%",
				"%title%",
				"%title%",
				&boolTrue,
				entity.TypeMovie,
				entity.StatusFinished,
				entity.SeasonFall,
				2024,
				1.0,
				2.0,
				2000,
				2001,
				1,
			},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:       nil,
			queryCountCalled: true,
			queryCount:       `SELECT count(*) FROM "anime" join (SELECT "anime_id" FROM "anime_genre" WHERE genre_id = $1) ag on ag.anime_id = id join (SELECT "anime_id" FROM "anime_studio" WHERE studio_id = $2) ast on ast.anime_id = id WHERE (lower(title) like lower($3) or lower(title_synonym) like lower($4) or lower(title_english) like lower($5) or lower(title_japanese) like lower($6)) AND nsfw = $7 AND type = $8 AND status = $9 AND season = $10 AND season_year = $11 AND mean >= $12 AND mean <= $13 AND start_year >= $14 AND start_year <= $15 AND "anime"."deleted_at" IS NULL`,
			queryCountArgs: []driver.Value{
				3,
				4,
				"%title%",
				"%title%",
				"%title%",
				"%title%",
				&boolTrue,
				entity.TypeMovie,
				entity.StatusFinished,
				entity.SeasonFall,
				2024,
				1.0,
				2.0,
				2000,
				2001,
			},
			queryCountReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"count"}).AddRow(1)},
			queryCountError:  nil,
			expectedData:     []*entity.Anime{{ID: 1}},
			expectedTotal:    1,
			expectedCode:     http.StatusOK,
			expectedError:    nil,
		},
		{
			name: "ok-sort-title-desc",
			param: entity.GetRequest{
				Title:           "title",
				NSFW:            &boolTrue,
				Type:            entity.TypeMovie,
				Status:          entity.StatusFinished,
				Season:          entity.SeasonFall,
				SeasonYear:      2024,
				StartMean:       1,
				EndMean:         2,
				StartAiringYear: 2000,
				EndAiringYear:   2001,
				GenreID:         3,
				StudioID:        4,
				Sort:            entity.SortTitleDesc,
				Limit:           1,
			},
			query: `SELECT "anime"."id","anime"."title","anime"."title_synonym","anime"."title_english","anime"."title_japanese","anime"."picture","anime"."start_day","anime"."start_month","anime"."start_year","anime"."end_day","anime"."end_month","anime"."end_year","anime"."synopsis","anime"."nsfw","anime"."type","anime"."status","anime"."episode","anime"."episode_duration","anime"."season","anime"."season_year","anime"."broadcast_day","anime"."broadcast_time","anime"."source","anime"."rating","anime"."background","anime"."mean","anime"."rank","anime"."popularity","anime"."member","anime"."voter","anime"."user_watching","anime"."user_completed","anime"."user_on_hold","anime"."user_dropped","anime"."user_planned","anime"."created_at","anime"."updated_at","anime"."deleted_at" FROM "anime" join (SELECT "anime_id" FROM "anime_genre" WHERE genre_id = $1) ag on ag.anime_id = id join (SELECT "anime_id" FROM "anime_studio" WHERE studio_id = $2) ast on ast.anime_id = id WHERE (lower(title) like lower($3) or lower(title_synonym) like lower($4) or lower(title_english) like lower($5) or lower(title_japanese) like lower($6)) AND nsfw = $7 AND type = $8 AND status = $9 AND season = $10 AND season_year = $11 AND mean >= $12 AND mean <= $13 AND start_year >= $14 AND start_year <= $15 AND "anime"."deleted_at" IS NULL ORDER BY lower(title) desc LIMIT $16`,
			queryArgs: []driver.Value{
				3,
				4,
				"%title%",
				"%title%",
				"%title%",
				"%title%",
				&boolTrue,
				entity.TypeMovie,
				entity.StatusFinished,
				entity.SeasonFall,
				2024,
				1.0,
				2.0,
				2000,
				2001,
				1,
			},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:       nil,
			queryCountCalled: true,
			queryCount:       `SELECT count(*) FROM "anime" join (SELECT "anime_id" FROM "anime_genre" WHERE genre_id = $1) ag on ag.anime_id = id join (SELECT "anime_id" FROM "anime_studio" WHERE studio_id = $2) ast on ast.anime_id = id WHERE (lower(title) like lower($3) or lower(title_synonym) like lower($4) or lower(title_english) like lower($5) or lower(title_japanese) like lower($6)) AND nsfw = $7 AND type = $8 AND status = $9 AND season = $10 AND season_year = $11 AND mean >= $12 AND mean <= $13 AND start_year >= $14 AND start_year <= $15 AND "anime"."deleted_at" IS NULL`,
			queryCountArgs: []driver.Value{
				3,
				4,
				"%title%",
				"%title%",
				"%title%",
				"%title%",
				&boolTrue,
				entity.TypeMovie,
				entity.StatusFinished,
				entity.SeasonFall,
				2024,
				1.0,
				2.0,
				2000,
				2001,
			},
			queryCountReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"count"}).AddRow(1)},
			queryCountError:  nil,
			expectedData:     []*entity.Anime{{ID: 1}},
			expectedTotal:    1,
			expectedCode:     http.StatusOK,
			expectedError:    nil,
		},
		{
			name: "ok-sort-start-date-asc",
			param: entity.GetRequest{
				Title:           "title",
				NSFW:            &boolTrue,
				Type:            entity.TypeMovie,
				Status:          entity.StatusFinished,
				Season:          entity.SeasonFall,
				SeasonYear:      2024,
				StartMean:       1,
				EndMean:         2,
				StartAiringYear: 2000,
				EndAiringYear:   2001,
				GenreID:         3,
				StudioID:        4,
				Sort:            entity.SortStartDateAsc,
				Limit:           1,
			},
			query: `SELECT "anime"."id","anime"."title","anime"."title_synonym","anime"."title_english","anime"."title_japanese","anime"."picture","anime"."start_day","anime"."start_month","anime"."start_year","anime"."end_day","anime"."end_month","anime"."end_year","anime"."synopsis","anime"."nsfw","anime"."type","anime"."status","anime"."episode","anime"."episode_duration","anime"."season","anime"."season_year","anime"."broadcast_day","anime"."broadcast_time","anime"."source","anime"."rating","anime"."background","anime"."mean","anime"."rank","anime"."popularity","anime"."member","anime"."voter","anime"."user_watching","anime"."user_completed","anime"."user_on_hold","anime"."user_dropped","anime"."user_planned","anime"."created_at","anime"."updated_at","anime"."deleted_at" FROM "anime" join (SELECT "anime_id" FROM "anime_genre" WHERE genre_id = $1) ag on ag.anime_id = id join (SELECT "anime_id" FROM "anime_studio" WHERE studio_id = $2) ast on ast.anime_id = id WHERE (lower(title) like lower($3) or lower(title_synonym) like lower($4) or lower(title_english) like lower($5) or lower(title_japanese) like lower($6)) AND nsfw = $7 AND type = $8 AND status = $9 AND season = $10 AND season_year = $11 AND mean >= $12 AND mean <= $13 AND start_year >= $14 AND start_year <= $15 AND "anime"."deleted_at" IS NULL ORDER BY start_year asc, start_month asc, start_day asc LIMIT $16`,
			queryArgs: []driver.Value{
				3,
				4,
				"%title%",
				"%title%",
				"%title%",
				"%title%",
				&boolTrue,
				entity.TypeMovie,
				entity.StatusFinished,
				entity.SeasonFall,
				2024,
				1.0,
				2.0,
				2000,
				2001,
				1,
			},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:       nil,
			queryCountCalled: true,
			queryCount:       `SELECT count(*) FROM "anime" join (SELECT "anime_id" FROM "anime_genre" WHERE genre_id = $1) ag on ag.anime_id = id join (SELECT "anime_id" FROM "anime_studio" WHERE studio_id = $2) ast on ast.anime_id = id WHERE (lower(title) like lower($3) or lower(title_synonym) like lower($4) or lower(title_english) like lower($5) or lower(title_japanese) like lower($6)) AND nsfw = $7 AND type = $8 AND status = $9 AND season = $10 AND season_year = $11 AND mean >= $12 AND mean <= $13 AND start_year >= $14 AND start_year <= $15 AND "anime"."deleted_at" IS NULL`,
			queryCountArgs: []driver.Value{
				3,
				4,
				"%title%",
				"%title%",
				"%title%",
				"%title%",
				&boolTrue,
				entity.TypeMovie,
				entity.StatusFinished,
				entity.SeasonFall,
				2024,
				1.0,
				2.0,
				2000,
				2001,
			},
			queryCountReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"count"}).AddRow(1)},
			queryCountError:  nil,
			expectedData:     []*entity.Anime{{ID: 1}},
			expectedTotal:    1,
			expectedCode:     http.StatusOK,
			expectedError:    nil,
		},
		{
			name: "ok-sort-episode-desc",
			param: entity.GetRequest{
				Title:           "title",
				NSFW:            &boolTrue,
				Type:            entity.TypeMovie,
				Status:          entity.StatusFinished,
				Season:          entity.SeasonFall,
				SeasonYear:      2024,
				StartMean:       1,
				EndMean:         2,
				StartAiringYear: 2000,
				EndAiringYear:   2001,
				GenreID:         3,
				StudioID:        4,
				Sort:            "-EPISODE",
				Limit:           1,
			},
			query: `SELECT "anime"."id","anime"."title","anime"."title_synonym","anime"."title_english","anime"."title_japanese","anime"."picture","anime"."start_day","anime"."start_month","anime"."start_year","anime"."end_day","anime"."end_month","anime"."end_year","anime"."synopsis","anime"."nsfw","anime"."type","anime"."status","anime"."episode","anime"."episode_duration","anime"."season","anime"."season_year","anime"."broadcast_day","anime"."broadcast_time","anime"."source","anime"."rating","anime"."background","anime"."mean","anime"."rank","anime"."popularity","anime"."member","anime"."voter","anime"."user_watching","anime"."user_completed","anime"."user_on_hold","anime"."user_dropped","anime"."user_planned","anime"."created_at","anime"."updated_at","anime"."deleted_at" FROM "anime" join (SELECT "anime_id" FROM "anime_genre" WHERE genre_id = $1) ag on ag.anime_id = id join (SELECT "anime_id" FROM "anime_studio" WHERE studio_id = $2) ast on ast.anime_id = id WHERE (lower(title) like lower($3) or lower(title_synonym) like lower($4) or lower(title_english) like lower($5) or lower(title_japanese) like lower($6)) AND nsfw = $7 AND type = $8 AND status = $9 AND season = $10 AND season_year = $11 AND mean >= $12 AND mean <= $13 AND start_year >= $14 AND start_year <= $15 AND "anime"."deleted_at" IS NULL ORDER BY episode desc LIMIT $16`,
			queryArgs: []driver.Value{
				3,
				4,
				"%title%",
				"%title%",
				"%title%",
				"%title%",
				&boolTrue,
				entity.TypeMovie,
				entity.StatusFinished,
				entity.SeasonFall,
				2024,
				1.0,
				2.0,
				2000,
				2001,
				1,
			},
			queryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:       nil,
			queryCountCalled: true,
			queryCount:       `SELECT count(*) FROM "anime" join (SELECT "anime_id" FROM "anime_genre" WHERE genre_id = $1) ag on ag.anime_id = id join (SELECT "anime_id" FROM "anime_studio" WHERE studio_id = $2) ast on ast.anime_id = id WHERE (lower(title) like lower($3) or lower(title_synonym) like lower($4) or lower(title_english) like lower($5) or lower(title_japanese) like lower($6)) AND nsfw = $7 AND type = $8 AND status = $9 AND season = $10 AND season_year = $11 AND mean >= $12 AND mean <= $13 AND start_year >= $14 AND start_year <= $15 AND "anime"."deleted_at" IS NULL`,
			queryCountArgs: []driver.Value{
				3,
				4,
				"%title%",
				"%title%",
				"%title%",
				"%title%",
				&boolTrue,
				entity.TypeMovie,
				entity.StatusFinished,
				entity.SeasonFall,
				2024,
				1.0,
				2.0,
				2000,
				2001,
			},
			queryCountReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"count"}).AddRow(1)},
			queryCountError:  nil,
			expectedData:     []*entity.Anime{{ID: 1}},
			expectedTotal:    1,
			expectedCode:     http.StatusOK,
			expectedError:    nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			if test.queryCountCalled {
				suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.queryCount)).
					WithArgs(test.queryCountArgs...).
					WillReturnRows(test.queryCountReturn...).
					WillReturnError(test.queryCountError)
			}

			data, total, code, err := suite.sql.Get(ctx, test.param)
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
		name                    string
		param                   int64
		queryAnime              string
		queryAnimeArgs          []driver.Value
		queryAnimeReturn        []*sqlmock.Rows
		queryAnimeError         error
		queryAnimeGenreCalled   bool
		queryAnimeGenre         string
		queryAnimeGenreArgs     []driver.Value
		queryAnimeGenreReturn   []*sqlmock.Rows
		queryAnimeGenreError    error
		queryAnimePictureCalled bool
		queryAnimePicture       string
		queryAnimePictureArgs   []driver.Value
		queryAnimePictureReturn []*sqlmock.Rows
		queryAnimePictureError  error
		queryAnimeRelatedCalled bool
		queryAnimeRelated       string
		queryAnimeRelatedArgs   []driver.Value
		queryAnimeRelatedReturn []*sqlmock.Rows
		queryAnimeRelatedError  error
		queryAnimeStudioCalled  bool
		queryAnimeStudio        string
		queryAnimeStudioArgs    []driver.Value
		queryAnimeStudioReturn  []*sqlmock.Rows
		queryAnimeStudioError   error
		expectedData            *entity.Anime
		expectedCode            int
		expectedError           error
	}{
		{
			name:             "error-anime-not-found",
			param:            1,
			queryAnime:       `SELECT * FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			queryAnimeArgs:   []driver.Value{1, 1},
			queryAnimeReturn: nil,
			queryAnimeError:  gorm.ErrRecordNotFound,
			expectedData:     nil,
			expectedCode:     http.StatusNotFound,
			expectedError:    errors.ErrAnimeNotFound,
		},
		{
			name:             "error-anime",
			param:            1,
			queryAnime:       `SELECT * FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			queryAnimeArgs:   []driver.Value{1, 1},
			queryAnimeReturn: nil,
			queryAnimeError:  errDummy,
			expectedData:     nil,
			expectedCode:     http.StatusInternalServerError,
			expectedError:    errors.ErrInternalDB,
		},
		{
			name:                  "error-anime-genre",
			param:                 1,
			queryAnime:            `SELECT * FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			queryAnimeArgs:        []driver.Value{1, 1},
			queryAnimeReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryAnimeError:       nil,
			queryAnimeGenreCalled: true,
			queryAnimeGenre:       `SELECT * FROM "anime_genre" WHERE anime_id = $1`,
			queryAnimeGenreArgs:   []driver.Value{1},
			queryAnimeGenreReturn: nil,
			queryAnimeGenreError:  errDummy,
			expectedData:          nil,
			expectedCode:          http.StatusInternalServerError,
			expectedError:         errors.ErrInternalDB,
		},
		{
			name:                    "error-anime-picture",
			param:                   1,
			queryAnime:              `SELECT * FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			queryAnimeArgs:          []driver.Value{1, 1},
			queryAnimeReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryAnimeError:         nil,
			queryAnimeGenreCalled:   true,
			queryAnimeGenre:         `SELECT * FROM "anime_genre" WHERE anime_id = $1`,
			queryAnimeGenreArgs:     []driver.Value{1},
			queryAnimeGenreReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"genre_id"}).AddRow(2)},
			queryAnimeGenreError:    nil,
			queryAnimePictureCalled: true,
			queryAnimePicture:       `SELECT * FROM "anime_picture" WHERE anime_id = $1`,
			queryAnimePictureArgs:   []driver.Value{1},
			queryAnimePictureReturn: nil,
			queryAnimePictureError:  errDummy,
			expectedData:            nil,
			expectedCode:            http.StatusInternalServerError,
			expectedError:           errors.ErrInternalDB,
		},
		{
			name:                    "error-anime-related",
			param:                   1,
			queryAnime:              `SELECT * FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			queryAnimeArgs:          []driver.Value{1, 1},
			queryAnimeReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryAnimeError:         nil,
			queryAnimeGenreCalled:   true,
			queryAnimeGenre:         `SELECT * FROM "anime_genre" WHERE anime_id = $1`,
			queryAnimeGenreArgs:     []driver.Value{1},
			queryAnimeGenreReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"genre_id"}).AddRow(2)},
			queryAnimeGenreError:    nil,
			queryAnimePictureCalled: true,
			queryAnimePicture:       `SELECT * FROM "anime_picture" WHERE anime_id = $1`,
			queryAnimePictureArgs:   []driver.Value{1},
			queryAnimePictureReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"url"}).AddRow("url")},
			queryAnimePictureError:  nil,
			queryAnimeRelatedCalled: true,
			queryAnimeRelated:       `SELECT * FROM "anime_related" WHERE anime_id1 = $1`,
			queryAnimeRelatedArgs:   []driver.Value{1},
			queryAnimeRelatedReturn: nil,
			queryAnimeRelatedError:  errDummy,
			expectedData:            nil,
			expectedCode:            http.StatusInternalServerError,
			expectedError:           errors.ErrInternalDB,
		},
		{
			name:                    "error-anime-studio",
			param:                   1,
			queryAnime:              `SELECT * FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			queryAnimeArgs:          []driver.Value{1, 1},
			queryAnimeReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryAnimeError:         nil,
			queryAnimeGenreCalled:   true,
			queryAnimeGenre:         `SELECT * FROM "anime_genre" WHERE anime_id = $1`,
			queryAnimeGenreArgs:     []driver.Value{1},
			queryAnimeGenreReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"genre_id"}).AddRow(2)},
			queryAnimeGenreError:    nil,
			queryAnimePictureCalled: true,
			queryAnimePicture:       `SELECT * FROM "anime_picture" WHERE anime_id = $1`,
			queryAnimePictureArgs:   []driver.Value{1},
			queryAnimePictureReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"url"}).AddRow("url")},
			queryAnimePictureError:  nil,
			queryAnimeRelatedCalled: true,
			queryAnimeRelated:       `SELECT * FROM "anime_related" WHERE anime_id1 = $1`,
			queryAnimeRelatedArgs:   []driver.Value{1},
			queryAnimeRelatedReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"anime_id2", "relation"}).AddRow(3, "SEQUEL")},
			queryAnimeRelatedError:  nil,
			queryAnimeStudioCalled:  true,
			queryAnimeStudio:        `SELECT * FROM "anime_studio" WHERE anime_id = $1`,
			queryAnimeStudioArgs:    []driver.Value{1},
			queryAnimeStudioReturn:  nil,
			queryAnimeStudioError:   errDummy,
			expectedData:            nil,
			expectedCode:            http.StatusInternalServerError,
			expectedError:           errors.ErrInternalDB,
		},
		{
			name:                    "ok",
			param:                   1,
			queryAnime:              `SELECT * FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			queryAnimeArgs:          []driver.Value{1, 1},
			queryAnimeReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryAnimeError:         nil,
			queryAnimeGenreCalled:   true,
			queryAnimeGenre:         `SELECT * FROM "anime_genre" WHERE anime_id = $1`,
			queryAnimeGenreArgs:     []driver.Value{1},
			queryAnimeGenreReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"genre_id"}).AddRow(2)},
			queryAnimeGenreError:    nil,
			queryAnimePictureCalled: true,
			queryAnimePicture:       `SELECT * FROM "anime_picture" WHERE anime_id = $1`,
			queryAnimePictureArgs:   []driver.Value{1},
			queryAnimePictureReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"url"}).AddRow("url")},
			queryAnimePictureError:  nil,
			queryAnimeRelatedCalled: true,
			queryAnimeRelated:       `SELECT * FROM "anime_related" WHERE anime_id1 = $1`,
			queryAnimeRelatedArgs:   []driver.Value{1},
			queryAnimeRelatedReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"anime_id2", "relation"}).AddRow(3, "SEQUEL")},
			queryAnimeRelatedError:  nil,
			queryAnimeStudioCalled:  true,
			queryAnimeStudio:        `SELECT * FROM "anime_studio" WHERE anime_id = $1`,
			queryAnimeStudioArgs:    []driver.Value{1},
			queryAnimeStudioReturn:  []*sqlmock.Rows{sqlmock.NewRows([]string{"studio_id"}).AddRow(3)},
			queryAnimeStudioError:   nil,
			expectedData: &entity.Anime{
				ID:        1,
				GenreIDs:  []int64{2},
				Pictures:  []string{"url"},
				Related:   []entity.Related{{ID: 3, Relation: entity.RelationSequel}},
				StudioIDs: []int64{3},
			},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.queryAnime)).
				WithArgs(test.queryAnimeArgs...).
				WillReturnRows(test.queryAnimeReturn...).
				WillReturnError(test.queryAnimeError)

			if test.queryAnimeGenreCalled {
				suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.queryAnimeGenre)).
					WithArgs(test.queryAnimeGenreArgs...).
					WillReturnRows(test.queryAnimeGenreReturn...).
					WillReturnError(test.queryAnimeGenreError)
			}

			if test.queryAnimePictureCalled {
				suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.queryAnimePicture)).
					WithArgs(test.queryAnimePictureArgs...).
					WillReturnRows(test.queryAnimePictureReturn...).
					WillReturnError(test.queryAnimePictureError)
			}

			if test.queryAnimeRelatedCalled {
				suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.queryAnimeRelated)).
					WithArgs(test.queryAnimeRelatedArgs...).
					WillReturnRows(test.queryAnimeRelatedReturn...).
					WillReturnError(test.queryAnimeRelatedError)
			}

			if test.queryAnimeStudioCalled {
				suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.queryAnimeStudio)).
					WithArgs(test.queryAnimeStudioArgs...).
					WillReturnRows(test.queryAnimeStudioReturn...).
					WillReturnError(test.queryAnimeStudioError)
			}

			data, code, err := suite.sql.GetByID(ctx, test.param)
			suite.Equal(test.expectedData, data)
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
		param         []int64
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  []*entity.Anime
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			param:         []int64{1},
			query:         `SELECT * FROM "anime" WHERE id in ($1) AND "anime"."deleted_at" IS NULL`,
			queryArgs:     []driver.Value{1},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  nil,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:          "ok",
			param:         []int64{1},
			query:         `SELECT * FROM "anime" WHERE id in ($1) AND "anime"."deleted_at" IS NULL`,
			queryArgs:     []driver.Value{1},
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:    nil,
			expectedData:  []*entity.Anime{{ID: 1}},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetByIDs(ctx, test.param)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestUpdate() {
	ctx := context.Background()

	anime := entity.Anime{
		ID:    1,
		Title: "title",
		AlternativeTitle: entity.AlternativeTitle{
			Synonyms: []string{},
		},
		GenreIDs:  []int64{2},
		Pictures:  []string{"www"},
		Related:   []entity.Related{{ID: 3, Relation: entity.RelationFullStory}},
		StudioIDs: []int64{4},
	}

	tests := []struct {
		name                     string
		param                    entity.Anime
		beginError               error
		selectCalled             bool
		selectQuery              string
		selectQueryArgs          []driver.Value
		selectQueryReturn        []*sqlmock.Rows
		selectQueryError         error
		saveCalled               bool
		saveQuery                string
		saveQueryArgs            []driver.Value
		saveQueryResult          driver.Result
		saveQueryError           error
		deleteGenreCalled        bool
		deleteGenreQuery         string
		deleteGenreQueryArgs     []driver.Value
		deleteGenreQueryResult   driver.Result
		deleteGenreQueryError    error
		createGenreCalled        bool
		createGenreQuery         string
		createGenreQueryArgs     []driver.Value
		createGenreQueryResult   driver.Result
		createGenreQueryError    error
		deletePictureCalled      bool
		deletePictureQuery       string
		deletePictureQueryArgs   []driver.Value
		deletePictureQueryResult driver.Result
		deletePictureQueryError  error
		createPictureCalled      bool
		createPictureQuery       string
		createPictureQueryArgs   []driver.Value
		createPictureQueryResult driver.Result
		createPictureQueryError  error
		deleteRelatedCalled      bool
		deleteRelatedQuery       string
		deleteRelatedQueryArgs   []driver.Value
		deleteRelatedQueryResult driver.Result
		deleteRelatedQueryError  error
		createRelatedCalled      bool
		createRelatedQuery       string
		createRelatedQueryArgs   []driver.Value
		createRelatedQueryResult driver.Result
		createRelatedQueryError  error
		deleteStudioCalled       bool
		deleteStudioQuery        string
		deleteStudioQueryArgs    []driver.Value
		deleteStudioQueryResult  driver.Result
		deleteStudioQueryError   error
		createStudioCalled       bool
		createStudioQuery        string
		createStudioQueryArgs    []driver.Value
		createStudioQueryResult  driver.Result
		createStudioQueryError   error
		createHistoryCalled      bool
		createHistoryQuery       string
		createHistoryQueryArgs   []driver.Value
		createHistoryQueryReturn []*sqlmock.Rows
		createHistoryQueryError  error
		rollbackCalled           bool
		commitCalled             bool
		commitError              error
		expectedCode             int
		expectedError            error
	}{
		{
			name:          "error-begin",
			param:         anime,
			beginError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:              "error-select",
			param:             anime,
			selectCalled:      true,
			selectQuery:       `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:   []driver.Value{1, 1},
			selectQueryReturn: []*sqlmock.Rows{},
			selectQueryError:  errDummy,
			rollbackCalled:    true,
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errors.ErrInternalDB,
		},
		{
			name:              "error-save",
			param:             anime,
			selectCalled:      true,
			selectQuery:       `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:   []driver.Value{1, 1},
			selectQueryReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:  nil,
			saveCalled:        true,
			saveQuery:         `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:     []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryError:    errDummy,
			rollbackCalled:    true,
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errors.ErrInternalDB,
		},
		{
			name:                  "error-delete-genre",
			param:                 anime,
			selectCalled:          true,
			selectQuery:           `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:       []driver.Value{1, 1},
			selectQueryReturn:     []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:      nil,
			saveCalled:            true,
			saveQuery:             `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:         []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryResult:       sqlmock.NewResult(0, 1),
			saveQueryError:        nil,
			deleteGenreCalled:     true,
			deleteGenreQuery:      `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteGenreQueryArgs:  []driver.Value{1},
			deleteGenreQueryError: errDummy,
			rollbackCalled:        true,
			expectedCode:          http.StatusInternalServerError,
			expectedError:         errors.ErrInternalDB,
		},
		{
			name:                   "error-create-genre",
			param:                  anime,
			selectCalled:           true,
			selectQuery:            `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:        []driver.Value{1, 1},
			selectQueryReturn:      []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:       nil,
			saveCalled:             true,
			saveQuery:              `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:          []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryResult:        sqlmock.NewResult(0, 1),
			saveQueryError:         nil,
			deleteGenreCalled:      true,
			deleteGenreQuery:       `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteGenreQueryArgs:   []driver.Value{1},
			deleteGenreQueryResult: sqlmock.NewResult(0, 1),
			deleteGenreQueryError:  nil,
			createGenreCalled:      true,
			createGenreQuery:       `INSERT INTO "anime_genre" ("anime_id","genre_id") VALUES ($1,$2)`,
			createGenreQueryArgs:   []driver.Value{1, 2},
			createGenreQueryError:  errDummy,
			rollbackCalled:         true,
			expectedCode:           http.StatusInternalServerError,
			expectedError:          errors.ErrInternalDB,
		},
		{
			name:                     "error-delete-picture",
			param:                    anime,
			selectCalled:             true,
			selectQuery:              `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:          []driver.Value{1, 1},
			selectQueryReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:         nil,
			saveCalled:               true,
			saveQuery:                `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:            []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryResult:          sqlmock.NewResult(0, 1),
			saveQueryError:           nil,
			deleteGenreCalled:        true,
			deleteGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteGenreQueryArgs:     []driver.Value{1},
			deleteGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteGenreQueryError:    nil,
			createGenreCalled:        true,
			createGenreQuery:         `INSERT INTO "anime_genre" ("anime_id","genre_id") VALUES ($1,$2)`,
			createGenreQueryArgs:     []driver.Value{1, 2},
			createGenreQueryResult:   sqlmock.NewResult(0, 1),
			createGenreQueryError:    nil,
			deletePictureCalled:      true,
			deletePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deletePictureQueryArgs:   []driver.Value{1},
			deletePictureQueryResult: sqlmock.NewResult(0, 1),
			deletePictureQueryError:  errDummy,
			rollbackCalled:           true,
			expectedCode:             http.StatusInternalServerError,
			expectedError:            errors.ErrInternalDB,
		},
		{
			name:                     "error-create-picture",
			param:                    anime,
			selectCalled:             true,
			selectQuery:              `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:          []driver.Value{1, 1},
			selectQueryReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:         nil,
			saveCalled:               true,
			saveQuery:                `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:            []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryResult:          sqlmock.NewResult(0, 1),
			saveQueryError:           nil,
			deleteGenreCalled:        true,
			deleteGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteGenreQueryArgs:     []driver.Value{1},
			deleteGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteGenreQueryError:    nil,
			createGenreCalled:        true,
			createGenreQuery:         `INSERT INTO "anime_genre" ("anime_id","genre_id") VALUES ($1,$2)`,
			createGenreQueryArgs:     []driver.Value{1, 2},
			createGenreQueryResult:   sqlmock.NewResult(0, 1),
			createGenreQueryError:    nil,
			deletePictureCalled:      true,
			deletePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deletePictureQueryArgs:   []driver.Value{1},
			deletePictureQueryResult: sqlmock.NewResult(0, 1),
			deletePictureQueryError:  nil,
			createPictureCalled:      true,
			createPictureQuery:       `INSERT INTO "anime_picture" ("anime_id","url") VALUES ($1,$2)`,
			createPictureQueryArgs:   []driver.Value{1, "www"},
			createPictureQueryResult: sqlmock.NewResult(0, 1),
			createPictureQueryError:  errDummy,
			rollbackCalled:           true,
			expectedCode:             http.StatusInternalServerError,
			expectedError:            errors.ErrInternalDB,
		},
		{
			name:                     "error-delete-related",
			param:                    anime,
			selectCalled:             true,
			selectQuery:              `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:          []driver.Value{1, 1},
			selectQueryReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:         nil,
			saveCalled:               true,
			saveQuery:                `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:            []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryResult:          sqlmock.NewResult(0, 1),
			saveQueryError:           nil,
			deleteGenreCalled:        true,
			deleteGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteGenreQueryArgs:     []driver.Value{1},
			deleteGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteGenreQueryError:    nil,
			createGenreCalled:        true,
			createGenreQuery:         `INSERT INTO "anime_genre" ("anime_id","genre_id") VALUES ($1,$2)`,
			createGenreQueryArgs:     []driver.Value{1, 2},
			createGenreQueryResult:   sqlmock.NewResult(0, 1),
			createGenreQueryError:    nil,
			deletePictureCalled:      true,
			deletePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deletePictureQueryArgs:   []driver.Value{1},
			deletePictureQueryResult: sqlmock.NewResult(0, 1),
			deletePictureQueryError:  nil,
			createPictureCalled:      true,
			createPictureQuery:       `INSERT INTO "anime_picture" ("anime_id","url") VALUES ($1,$2)`,
			createPictureQueryArgs:   []driver.Value{1, "www"},
			createPictureQueryResult: sqlmock.NewResult(0, 1),
			createPictureQueryError:  nil,
			deleteRelatedCalled:      true,
			deleteRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1`,
			deleteRelatedQueryArgs:   []driver.Value{1},
			deleteRelatedQueryResult: sqlmock.NewResult(0, 1),
			deleteRelatedQueryError:  errDummy,
			rollbackCalled:           true,
			expectedCode:             http.StatusInternalServerError,
			expectedError:            errors.ErrInternalDB,
		},
		{
			name:                     "error-create-related",
			param:                    anime,
			selectCalled:             true,
			selectQuery:              `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:          []driver.Value{1, 1},
			selectQueryReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:         nil,
			saveCalled:               true,
			saveQuery:                `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:            []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryResult:          sqlmock.NewResult(0, 1),
			saveQueryError:           nil,
			deleteGenreCalled:        true,
			deleteGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteGenreQueryArgs:     []driver.Value{1},
			deleteGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteGenreQueryError:    nil,
			createGenreCalled:        true,
			createGenreQuery:         `INSERT INTO "anime_genre" ("anime_id","genre_id") VALUES ($1,$2)`,
			createGenreQueryArgs:     []driver.Value{1, 2},
			createGenreQueryResult:   sqlmock.NewResult(0, 1),
			createGenreQueryError:    nil,
			deletePictureCalled:      true,
			deletePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deletePictureQueryArgs:   []driver.Value{1},
			deletePictureQueryResult: sqlmock.NewResult(0, 1),
			deletePictureQueryError:  nil,
			createPictureCalled:      true,
			createPictureQuery:       `INSERT INTO "anime_picture" ("anime_id","url") VALUES ($1,$2)`,
			createPictureQueryArgs:   []driver.Value{1, "www"},
			createPictureQueryResult: sqlmock.NewResult(0, 1),
			createPictureQueryError:  nil,
			deleteRelatedCalled:      true,
			deleteRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1`,
			deleteRelatedQueryArgs:   []driver.Value{1},
			deleteRelatedQueryResult: sqlmock.NewResult(0, 1),
			deleteRelatedQueryError:  nil,
			createRelatedCalled:      true,
			createRelatedQuery:       `INSERT INTO "anime_related" ("anime_id1","anime_id2","relation") VALUES ($1,$2,$3)`,
			createRelatedQueryArgs:   []driver.Value{1, 3, "FULL_STORY"},
			createRelatedQueryResult: sqlmock.NewResult(0, 1),
			createRelatedQueryError:  errDummy,
			rollbackCalled:           true,
			expectedCode:             http.StatusInternalServerError,
			expectedError:            errors.ErrInternalDB,
		},
		{
			name:                     "error-delete-studio",
			param:                    anime,
			selectCalled:             true,
			selectQuery:              `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:          []driver.Value{1, 1},
			selectQueryReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:         nil,
			saveCalled:               true,
			saveQuery:                `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:            []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryResult:          sqlmock.NewResult(0, 1),
			saveQueryError:           nil,
			deleteGenreCalled:        true,
			deleteGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteGenreQueryArgs:     []driver.Value{1},
			deleteGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteGenreQueryError:    nil,
			createGenreCalled:        true,
			createGenreQuery:         `INSERT INTO "anime_genre" ("anime_id","genre_id") VALUES ($1,$2)`,
			createGenreQueryArgs:     []driver.Value{1, 2},
			createGenreQueryResult:   sqlmock.NewResult(0, 1),
			createGenreQueryError:    nil,
			deletePictureCalled:      true,
			deletePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deletePictureQueryArgs:   []driver.Value{1},
			deletePictureQueryResult: sqlmock.NewResult(0, 1),
			deletePictureQueryError:  nil,
			createPictureCalled:      true,
			createPictureQuery:       `INSERT INTO "anime_picture" ("anime_id","url") VALUES ($1,$2)`,
			createPictureQueryArgs:   []driver.Value{1, "www"},
			createPictureQueryResult: sqlmock.NewResult(0, 1),
			createPictureQueryError:  nil,
			deleteRelatedCalled:      true,
			deleteRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1`,
			deleteRelatedQueryArgs:   []driver.Value{1},
			deleteRelatedQueryResult: sqlmock.NewResult(0, 1),
			deleteRelatedQueryError:  nil,
			createRelatedCalled:      true,
			createRelatedQuery:       `INSERT INTO "anime_related" ("anime_id1","anime_id2","relation") VALUES ($1,$2,$3)`,
			createRelatedQueryArgs:   []driver.Value{1, 3, "FULL_STORY"},
			createRelatedQueryResult: sqlmock.NewResult(0, 1),
			createRelatedQueryError:  nil,
			deleteStudioCalled:       true,
			deleteStudioQuery:        `DELETE FROM "anime_studio" WHERE anime_id = $1`,
			deleteStudioQueryArgs:    []driver.Value{1},
			deleteStudioQueryResult:  sqlmock.NewResult(0, 1),
			deleteStudioQueryError:   errDummy,
			rollbackCalled:           true,
			expectedCode:             http.StatusInternalServerError,
			expectedError:            errors.ErrInternalDB,
		},
		{
			name:                     "error-create-studio",
			param:                    anime,
			selectCalled:             true,
			selectQuery:              `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:          []driver.Value{1, 1},
			selectQueryReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:         nil,
			saveCalled:               true,
			saveQuery:                `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:            []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryResult:          sqlmock.NewResult(0, 1),
			saveQueryError:           nil,
			deleteGenreCalled:        true,
			deleteGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteGenreQueryArgs:     []driver.Value{1},
			deleteGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteGenreQueryError:    nil,
			createGenreCalled:        true,
			createGenreQuery:         `INSERT INTO "anime_genre" ("anime_id","genre_id") VALUES ($1,$2)`,
			createGenreQueryArgs:     []driver.Value{1, 2},
			createGenreQueryResult:   sqlmock.NewResult(0, 1),
			createGenreQueryError:    nil,
			deletePictureCalled:      true,
			deletePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deletePictureQueryArgs:   []driver.Value{1},
			deletePictureQueryResult: sqlmock.NewResult(0, 1),
			deletePictureQueryError:  nil,
			createPictureCalled:      true,
			createPictureQuery:       `INSERT INTO "anime_picture" ("anime_id","url") VALUES ($1,$2)`,
			createPictureQueryArgs:   []driver.Value{1, "www"},
			createPictureQueryResult: sqlmock.NewResult(0, 1),
			createPictureQueryError:  nil,
			deleteRelatedCalled:      true,
			deleteRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1`,
			deleteRelatedQueryArgs:   []driver.Value{1},
			deleteRelatedQueryResult: sqlmock.NewResult(0, 1),
			deleteRelatedQueryError:  nil,
			createRelatedCalled:      true,
			createRelatedQuery:       `INSERT INTO "anime_related" ("anime_id1","anime_id2","relation") VALUES ($1,$2,$3)`,
			createRelatedQueryArgs:   []driver.Value{1, 3, "FULL_STORY"},
			createRelatedQueryResult: sqlmock.NewResult(0, 1),
			createRelatedQueryError:  nil,
			deleteStudioCalled:       true,
			deleteStudioQuery:        `DELETE FROM "anime_studio" WHERE anime_id = $1`,
			deleteStudioQueryArgs:    []driver.Value{1},
			deleteStudioQueryResult:  sqlmock.NewResult(0, 1),
			deleteStudioQueryError:   nil,
			createStudioCalled:       true,
			createStudioQuery:        `INSERT INTO "anime_studio" ("anime_id","studio_id") VALUES ($1,$2)`,
			createStudioQueryArgs:    []driver.Value{1, 4},
			createStudioQueryResult:  sqlmock.NewResult(0, 1),
			createStudioQueryError:   errDummy,
			rollbackCalled:           true,
			expectedCode:             http.StatusInternalServerError,
			expectedError:            errors.ErrInternalDB,
		},
		{
			name:                     "error-create-history",
			param:                    anime,
			selectCalled:             true,
			selectQuery:              `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:          []driver.Value{1, 1},
			selectQueryReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:         nil,
			saveCalled:               true,
			saveQuery:                `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:            []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryResult:          sqlmock.NewResult(0, 1),
			saveQueryError:           nil,
			deleteGenreCalled:        true,
			deleteGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteGenreQueryArgs:     []driver.Value{1},
			deleteGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteGenreQueryError:    nil,
			createGenreCalled:        true,
			createGenreQuery:         `INSERT INTO "anime_genre" ("anime_id","genre_id") VALUES ($1,$2)`,
			createGenreQueryArgs:     []driver.Value{1, 2},
			createGenreQueryResult:   sqlmock.NewResult(0, 1),
			createGenreQueryError:    nil,
			deletePictureCalled:      true,
			deletePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deletePictureQueryArgs:   []driver.Value{1},
			deletePictureQueryResult: sqlmock.NewResult(0, 1),
			deletePictureQueryError:  nil,
			createPictureCalled:      true,
			createPictureQuery:       `INSERT INTO "anime_picture" ("anime_id","url") VALUES ($1,$2)`,
			createPictureQueryArgs:   []driver.Value{1, "www"},
			createPictureQueryResult: sqlmock.NewResult(0, 1),
			createPictureQueryError:  nil,
			deleteRelatedCalled:      true,
			deleteRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1`,
			deleteRelatedQueryArgs:   []driver.Value{1},
			deleteRelatedQueryResult: sqlmock.NewResult(0, 1),
			deleteRelatedQueryError:  nil,
			createRelatedCalled:      true,
			createRelatedQuery:       `INSERT INTO "anime_related" ("anime_id1","anime_id2","relation") VALUES ($1,$2,$3)`,
			createRelatedQueryArgs:   []driver.Value{1, 3, "FULL_STORY"},
			createRelatedQueryResult: sqlmock.NewResult(0, 1),
			createRelatedQueryError:  nil,
			deleteStudioCalled:       true,
			deleteStudioQuery:        `DELETE FROM "anime_studio" WHERE anime_id = $1`,
			deleteStudioQueryArgs:    []driver.Value{1},
			deleteStudioQueryResult:  sqlmock.NewResult(0, 1),
			deleteStudioQueryError:   nil,
			createStudioCalled:       true,
			createStudioQuery:        `INSERT INTO "anime_studio" ("anime_id","studio_id") VALUES ($1,$2)`,
			createStudioQueryArgs:    []driver.Value{1, 4},
			createStudioQueryResult:  sqlmock.NewResult(0, 1),
			createStudioQueryError:   nil,
			createHistoryCalled:      true,
			createHistoryQuery:       `INSERT INTO "anime_stats_history" ("anime_id","mean","rank","popularity","member","voter","user_watching","user_completed","user_on_hold","user_dropped","user_planned","created_at") VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING "id`,
			createHistoryQueryArgs:   []driver.Value{1, 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, sqlmock.AnyArg()},
			createHistoryQueryReturn: []*sqlmock.Rows{},
			createHistoryQueryError:  errDummy,
			rollbackCalled:           true,
			expectedCode:             http.StatusInternalServerError,
			expectedError:            errors.ErrInternalDB,
		},
		{
			name:                     "error-commit",
			param:                    anime,
			selectCalled:             true,
			selectQuery:              `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:          []driver.Value{1, 1},
			selectQueryReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:         nil,
			saveCalled:               true,
			saveQuery:                `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:            []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryResult:          sqlmock.NewResult(0, 1),
			saveQueryError:           nil,
			deleteGenreCalled:        true,
			deleteGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteGenreQueryArgs:     []driver.Value{1},
			deleteGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteGenreQueryError:    nil,
			createGenreCalled:        true,
			createGenreQuery:         `INSERT INTO "anime_genre" ("anime_id","genre_id") VALUES ($1,$2)`,
			createGenreQueryArgs:     []driver.Value{1, 2},
			createGenreQueryResult:   sqlmock.NewResult(0, 1),
			createGenreQueryError:    nil,
			deletePictureCalled:      true,
			deletePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deletePictureQueryArgs:   []driver.Value{1},
			deletePictureQueryResult: sqlmock.NewResult(0, 1),
			deletePictureQueryError:  nil,
			createPictureCalled:      true,
			createPictureQuery:       `INSERT INTO "anime_picture" ("anime_id","url") VALUES ($1,$2)`,
			createPictureQueryArgs:   []driver.Value{1, "www"},
			createPictureQueryResult: sqlmock.NewResult(0, 1),
			createPictureQueryError:  nil,
			deleteRelatedCalled:      true,
			deleteRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1`,
			deleteRelatedQueryArgs:   []driver.Value{1},
			deleteRelatedQueryResult: sqlmock.NewResult(0, 1),
			deleteRelatedQueryError:  nil,
			createRelatedCalled:      true,
			createRelatedQuery:       `INSERT INTO "anime_related" ("anime_id1","anime_id2","relation") VALUES ($1,$2,$3)`,
			createRelatedQueryArgs:   []driver.Value{1, 3, "FULL_STORY"},
			createRelatedQueryResult: sqlmock.NewResult(0, 1),
			createRelatedQueryError:  nil,
			deleteStudioCalled:       true,
			deleteStudioQuery:        `DELETE FROM "anime_studio" WHERE anime_id = $1`,
			deleteStudioQueryArgs:    []driver.Value{1},
			deleteStudioQueryResult:  sqlmock.NewResult(0, 1),
			deleteStudioQueryError:   nil,
			createStudioCalled:       true,
			createStudioQuery:        `INSERT INTO "anime_studio" ("anime_id","studio_id") VALUES ($1,$2)`,
			createStudioQueryArgs:    []driver.Value{1, 4},
			createStudioQueryResult:  sqlmock.NewResult(0, 1),
			createStudioQueryError:   nil,
			createHistoryCalled:      true,
			createHistoryQuery:       `INSERT INTO "anime_stats_history" ("anime_id","mean","rank","popularity","member","voter","user_watching","user_completed","user_on_hold","user_dropped","user_planned","created_at") VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING "id`,
			createHistoryQueryArgs:   []driver.Value{1, 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, sqlmock.AnyArg()},
			createHistoryQueryReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			createHistoryQueryError:  nil,
			commitCalled:             true,
			commitError:              errDummy,
			expectedCode:             http.StatusInternalServerError,
			expectedError:            errors.ErrInternalDB,
		},
		{
			name:                     "ok",
			param:                    anime,
			selectCalled:             true,
			selectQuery:              `SELECT "created_at" FROM "anime" WHERE id = $1 AND "anime"."deleted_at" IS NULL ORDER BY "anime"."id" LIMIT $2`,
			selectQueryArgs:          []driver.Value{1, 1},
			selectQueryReturn:        []*sqlmock.Rows{sqlmock.NewRows([]string{"created_at"}).AddRow(suite.now)},
			selectQueryError:         nil,
			saveCalled:               true,
			saveQuery:                `UPDATE "anime" SET "title"=$1,"title_synonym"=$2,"title_english"=$3,"title_japanese"=$4,"picture"=$5,"start_day"=$6,"start_month"=$7,"start_year"=$8,"end_day"=$9,"end_month"=$10,"end_year"=$11,"synopsis"=$12,"nsfw"=$13,"type"=$14,"status"=$15,"episode"=$16,"episode_duration"=$17,"season"=$18,"season_year"=$19,"broadcast_day"=$20,"broadcast_time"=$21,"source"=$22,"rating"=$23,"background"=$24,"mean"=$25,"rank"=$26,"popularity"=$27,"member"=$28,"voter"=$29,"user_watching"=$30,"user_completed"=$31,"user_on_hold"=$32,"user_dropped"=$33,"user_planned"=$34,"created_at"=$35,"updated_at"=$36,"deleted_at"=$37 WHERE "anime"."deleted_at" IS NULL AND "id" = $38`,
			saveQueryArgs:            []driver.Value{anime.Title, "[]", "", "", "", 0, 0, 0, 0, 0, 0, "", false, "", "", 0, 0, "", 0, "", "", "", "", "", 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, suite.now, sqlmock.AnyArg(), nil, 1},
			saveQueryResult:          sqlmock.NewResult(0, 1),
			saveQueryError:           nil,
			deleteGenreCalled:        true,
			deleteGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteGenreQueryArgs:     []driver.Value{1},
			deleteGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteGenreQueryError:    nil,
			createGenreCalled:        true,
			createGenreQuery:         `INSERT INTO "anime_genre" ("anime_id","genre_id") VALUES ($1,$2)`,
			createGenreQueryArgs:     []driver.Value{1, 2},
			createGenreQueryResult:   sqlmock.NewResult(0, 1),
			createGenreQueryError:    nil,
			deletePictureCalled:      true,
			deletePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deletePictureQueryArgs:   []driver.Value{1},
			deletePictureQueryResult: sqlmock.NewResult(0, 1),
			deletePictureQueryError:  nil,
			createPictureCalled:      true,
			createPictureQuery:       `INSERT INTO "anime_picture" ("anime_id","url") VALUES ($1,$2)`,
			createPictureQueryArgs:   []driver.Value{1, "www"},
			createPictureQueryResult: sqlmock.NewResult(0, 1),
			createPictureQueryError:  nil,
			deleteRelatedCalled:      true,
			deleteRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1`,
			deleteRelatedQueryArgs:   []driver.Value{1},
			deleteRelatedQueryResult: sqlmock.NewResult(0, 1),
			deleteRelatedQueryError:  nil,
			createRelatedCalled:      true,
			createRelatedQuery:       `INSERT INTO "anime_related" ("anime_id1","anime_id2","relation") VALUES ($1,$2,$3)`,
			createRelatedQueryArgs:   []driver.Value{1, 3, "FULL_STORY"},
			createRelatedQueryResult: sqlmock.NewResult(0, 1),
			createRelatedQueryError:  nil,
			deleteStudioCalled:       true,
			deleteStudioQuery:        `DELETE FROM "anime_studio" WHERE anime_id = $1`,
			deleteStudioQueryArgs:    []driver.Value{1},
			deleteStudioQueryResult:  sqlmock.NewResult(0, 1),
			deleteStudioQueryError:   nil,
			createStudioCalled:       true,
			createStudioQuery:        `INSERT INTO "anime_studio" ("anime_id","studio_id") VALUES ($1,$2)`,
			createStudioQueryArgs:    []driver.Value{1, 4},
			createStudioQueryResult:  sqlmock.NewResult(0, 1),
			createStudioQueryError:   nil,
			createHistoryCalled:      true,
			createHistoryQuery:       `INSERT INTO "anime_stats_history" ("anime_id","mean","rank","popularity","member","voter","user_watching","user_completed","user_on_hold","user_dropped","user_planned","created_at") VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING "id`,
			createHistoryQueryArgs:   []driver.Value{1, 0.0, 0, 0, 0, 0, 0, 0, 0, 0, 0, sqlmock.AnyArg()},
			createHistoryQueryReturn: []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			createHistoryQueryError:  nil,
			commitCalled:             true,
			commitError:              nil,
			expectedCode:             http.StatusOK,
			expectedError:            nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectBegin().WillReturnError(test.beginError)

			if test.selectCalled {
				suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.selectQuery)).
					WithArgs(test.selectQueryArgs...).
					WillReturnRows(test.selectQueryReturn...).
					WillReturnError(test.selectQueryError)
			}

			if test.saveCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.saveQuery)).
					WithArgs(test.saveQueryArgs...).
					WillReturnResult(test.saveQueryResult).
					WillReturnError(test.saveQueryError)
			}

			if test.deleteGenreCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.deleteGenreQuery)).
					WithArgs(test.deleteGenreQueryArgs...).
					WillReturnResult(test.deleteGenreQueryResult).
					WillReturnError(test.deleteGenreQueryError)
			}

			if test.createGenreCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.createGenreQuery)).
					WithArgs(test.createGenreQueryArgs...).
					WillReturnResult(test.createGenreQueryResult).
					WillReturnError(test.createGenreQueryError)
			}

			if test.deletePictureCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.deletePictureQuery)).
					WithArgs(test.deletePictureQueryArgs...).
					WillReturnResult(test.deletePictureQueryResult).
					WillReturnError(test.deletePictureQueryError)
			}

			if test.createPictureCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.createPictureQuery)).
					WithArgs(test.createPictureQueryArgs...).
					WillReturnResult(test.createPictureQueryResult).
					WillReturnError(test.createPictureQueryError)
			}

			if test.deleteRelatedCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.deleteRelatedQuery)).
					WithArgs(test.deleteRelatedQueryArgs...).
					WillReturnResult(test.deleteRelatedQueryResult).
					WillReturnError(test.deleteRelatedQueryError)
			}

			if test.createRelatedCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.createRelatedQuery)).
					WithArgs(test.createRelatedQueryArgs...).
					WillReturnResult(test.createRelatedQueryResult).
					WillReturnError(test.createRelatedQueryError)
			}

			if test.deleteStudioCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.deleteStudioQuery)).
					WithArgs(test.deleteStudioQueryArgs...).
					WillReturnResult(test.deleteStudioQueryResult).
					WillReturnError(test.deleteStudioQueryError)
			}

			if test.createStudioCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.createStudioQuery)).
					WithArgs(test.createStudioQueryArgs...).
					WillReturnResult(test.createStudioQueryResult).
					WillReturnError(test.createStudioQueryError)
			}

			if test.createHistoryCalled {
				suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.createHistoryQuery)).
					WithArgs(test.createHistoryQueryArgs...).
					WillReturnRows(test.createHistoryQueryReturn...).
					WillReturnError(test.createHistoryQueryError)
			}

			if test.rollbackCalled {
				suite.dbMock.ExpectRollback()
			}

			if test.commitCalled {
				suite.dbMock.ExpectCommit().WillReturnError(test.commitError)
			}

			code, err := suite.sql.Update(ctx, test.param)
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
		id            int64
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  bool
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			id:            1,
			query:         `SELECT * FROM "anime" WHERE (id = $1 and ((status = $2 and updated_at >= $3) or (status = $4 and updated_at >= $5) or (status = $6 and updated_at >= $7))) AND "anime"."deleted_at" IS NULL LIMIT $8`,
			queryArgs:     []driver.Value{1, "FINISHED", suite.finishedAge, "RELEASING", suite.releasingAge, "NOT_YET", suite.notYetAge, 1},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  true,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:          "ok old",
			id:            1,
			query:         `SELECT * FROM "anime" WHERE (id = $1 and ((status = $2 and updated_at >= $3) or (status = $4 and updated_at >= $5) or (status = $6 and updated_at >= $7))) AND "anime"."deleted_at" IS NULL LIMIT $8`,
			queryArgs:     []driver.Value{1, "FINISHED", suite.finishedAge, "RELEASING", suite.releasingAge, "NOT_YET", suite.notYetAge, 1},
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"id"})},
			queryError:    nil,
			expectedData:  true,
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
		{
			name:          "ok not old",
			id:            1,
			query:         `SELECT * FROM "anime" WHERE (id = $1 and ((status = $2 and updated_at >= $3) or (status = $4 and updated_at >= $5) or (status = $6 and updated_at >= $7))) AND "anime"."deleted_at" IS NULL LIMIT $8`,
			queryArgs:     []driver.Value{1, "FINISHED", suite.finishedAge, "RELEASING", suite.releasingAge, "NOT_YET", suite.notYetAge, 1},
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:    nil,
			expectedData:  false,
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.IsOld(ctx, test.id)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestGetOldReleasingIDs() {
	ctx := context.Background()

	tests := []struct {
		name          string
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  []int64
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			query:         `SELECT "id" FROM "anime" WHERE (status = $1 and updated_at <= $2) AND "anime"."deleted_at" IS NULL`,
			queryArgs:     []driver.Value{"RELEASING", suite.releasingAge},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  nil,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:          "ok",
			query:         `SELECT "id" FROM "anime" WHERE (status = $1 and updated_at <= $2) AND "anime"."deleted_at" IS NULL`,
			queryArgs:     []driver.Value{"RELEASING", suite.releasingAge},
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:    nil,
			expectedData:  []int64{1},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetOldReleasingIDs(ctx)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestGetOldFinishedIDs() {
	ctx := context.Background()

	tests := []struct {
		name          string
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  []int64
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			query:         `SELECT "id" FROM "anime" WHERE (status = $1 and updated_at <= $2) AND "anime"."deleted_at" IS NULL`,
			queryArgs:     []driver.Value{"FINISHED", suite.finishedAge},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  nil,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:          "ok",
			query:         `SELECT "id" FROM "anime" WHERE (status = $1 and updated_at <= $2) AND "anime"."deleted_at" IS NULL`,
			queryArgs:     []driver.Value{"FINISHED", suite.finishedAge},
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:    nil,
			expectedData:  []int64{1},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetOldFinishedIDs(ctx)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestGetOldNotYetIDs() {
	ctx := context.Background()

	tests := []struct {
		name          string
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  []int64
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			query:         `SELECT "id" FROM "anime" WHERE (status = $1 and updated_at <= $2) AND "anime"."deleted_at" IS NULL`,
			queryArgs:     []driver.Value{"NOT_YET", suite.notYetAge},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  nil,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:          "ok",
			query:         `SELECT "id" FROM "anime" WHERE (status = $1 and updated_at <= $2) AND "anime"."deleted_at" IS NULL`,
			queryArgs:     []driver.Value{"NOT_YET", suite.notYetAge},
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:    nil,
			expectedData:  []int64{1},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetOldNotYetIDs(ctx)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestGetMaxID() {
	ctx := context.Background()

	tests := []struct {
		name          string
		query         string
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  int64
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			query:         `SELECT COALESCE(MAX(id), 1) FROM "anime" WHERE "anime"."deleted_at" IS NULL`,
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  0,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:          "ok",
			query:         `SELECT COALESCE(MAX(id), 1) FROM "anime" WHERE "anime"."deleted_at" IS NULL`,
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:    nil,
			expectedData:  1,
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetMaxID(ctx)
			suite.Equal(test.expectedData, data)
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
			query:         `SELECT "id" FROM "anime" WHERE "anime"."deleted_at" IS NULL`,
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  nil,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:          "ok",
			query:         `SELECT "id" FROM "anime" WHERE "anime"."deleted_at" IS NULL`,
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"id"}).AddRow(1)},
			queryError:    nil,
			expectedData:  []int64{1},
			expectedCode:  http.StatusOK,
			expectedError: nil,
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

func (suite *testSuite) TestGetRelatedByIDs() {
	ctx := context.Background()

	tests := []struct {
		name          string
		param         []int64
		query         string
		queryArgs     []driver.Value
		queryReturn   []*sqlmock.Rows
		queryError    error
		expectedData  []*entity.AnimeRelated
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			param:         []int64{1},
			query:         `SELECT * FROM "anime_related" WHERE anime_id1 in ($1)`,
			queryArgs:     []driver.Value{int64(1)},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  nil,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:          "ok",
			param:         []int64{1},
			query:         `SELECT * FROM "anime_related" WHERE anime_id1 in ($1)`,
			queryArgs:     []driver.Value{int64(1)},
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"anime_id1"}).AddRow(1)},
			queryError:    nil,
			expectedData:  []*entity.AnimeRelated{{AnimeID1: 1}},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WithArgs(test.queryArgs...).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetRelatedByIDs(ctx, test.param)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestDeleteByID() {
	ctx := context.Background()

	tests := []struct {
		name                          string
		param                         int64
		beginError                    error
		deleteAnimeCalled             bool
		deleteAnimeQuery              string
		deleteAnimeQueryArgs          []driver.Value
		deleteAnimeQueryResult        driver.Result
		deleteAnimeQueryError         error
		deleteAnimeGenreCalled        bool
		deleteAnimeGenreQuery         string
		deleteAnimeGenreQueryArgs     []driver.Value
		deleteAnimeGenreQueryResult   driver.Result
		deleteAnimeGenreQueryError    error
		deleteAnimePictureCalled      bool
		deleteAnimePictureQuery       string
		deleteAnimePictureQueryArgs   []driver.Value
		deleteAnimePictureQueryResult driver.Result
		deleteAnimePictureQueryError  error
		deleteAnimeRelatedCalled      bool
		deleteAnimeRelatedQuery       string
		deleteAnimeRelatedQueryArgs   []driver.Value
		deleteAnimeRelatedQueryResult driver.Result
		deleteAnimeRelatedQueryError  error
		deleteAnimeStudioCalled       bool
		deleteAnimeStudioQuery        string
		deleteAnimeStudioQueryArgs    []driver.Value
		deleteAnimeStudioQueryResult  driver.Result
		deleteAnimeStudioQueryError   error
		deleteAnimeHistoryCalled      bool
		deleteAnimeHistoryQuery       string
		deleteAnimeHistoryQueryArgs   []driver.Value
		deleteAnimeHistoryQueryResult driver.Result
		deleteAnimeHistoryQueryError  error
		rollbackCalled                bool
		commitCalled                  bool
		commitError                   error
		expectedCode                  int
		expectedError                 error
	}{
		{
			name:          "error-begin",
			param:         1,
			beginError:    errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name:                   "error-delete-anime",
			param:                  1,
			deleteAnimeCalled:      true,
			deleteAnimeQuery:       `UPDATE "anime" SET "deleted_at"=$1 WHERE id = $2 AND "anime"."deleted_at" IS NULL`,
			deleteAnimeQueryArgs:   []driver.Value{sqlmock.AnyArg(), 1},
			deleteAnimeQueryResult: nil,
			deleteAnimeQueryError:  errDummy,
			rollbackCalled:         true,
			expectedCode:           http.StatusInternalServerError,
			expectedError:          errors.ErrInternalDB,
		},
		{
			name:                        "error-delete-anime-genre",
			param:                       1,
			deleteAnimeCalled:           true,
			deleteAnimeQuery:            `UPDATE "anime" SET "deleted_at"=$1 WHERE id = $2 AND "anime"."deleted_at" IS NULL`,
			deleteAnimeQueryArgs:        []driver.Value{sqlmock.AnyArg(), 1},
			deleteAnimeQueryResult:      sqlmock.NewResult(0, 1),
			deleteAnimeGenreCalled:      true,
			deleteAnimeGenreQuery:       `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteAnimeGenreQueryArgs:   []driver.Value{1},
			deleteAnimeGenreQueryResult: nil,
			deleteAnimeGenreQueryError:  errDummy,
			rollbackCalled:              true,
			expectedCode:                http.StatusInternalServerError,
			expectedError:               errors.ErrInternalDB,
		},
		{
			name:                          "error-delete-anime-picture",
			param:                         1,
			deleteAnimeCalled:             true,
			deleteAnimeQuery:              `UPDATE "anime" SET "deleted_at"=$1 WHERE id = $2 AND "anime"."deleted_at" IS NULL`,
			deleteAnimeQueryArgs:          []driver.Value{sqlmock.AnyArg(), 1},
			deleteAnimeQueryResult:        sqlmock.NewResult(0, 1),
			deleteAnimeGenreCalled:        true,
			deleteAnimeGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteAnimeGenreQueryArgs:     []driver.Value{1},
			deleteAnimeGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteAnimePictureCalled:      true,
			deleteAnimePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deleteAnimePictureQueryArgs:   []driver.Value{1},
			deleteAnimePictureQueryResult: nil,
			deleteAnimePictureQueryError:  errDummy,
			rollbackCalled:                true,
			expectedCode:                  http.StatusInternalServerError,
			expectedError:                 errors.ErrInternalDB,
		},
		{
			name:                          "error-delete-anime-related",
			param:                         1,
			deleteAnimeCalled:             true,
			deleteAnimeQuery:              `UPDATE "anime" SET "deleted_at"=$1 WHERE id = $2 AND "anime"."deleted_at" IS NULL`,
			deleteAnimeQueryArgs:          []driver.Value{sqlmock.AnyArg(), 1},
			deleteAnimeQueryResult:        sqlmock.NewResult(0, 1),
			deleteAnimeGenreCalled:        true,
			deleteAnimeGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteAnimeGenreQueryArgs:     []driver.Value{1},
			deleteAnimeGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteAnimePictureCalled:      true,
			deleteAnimePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deleteAnimePictureQueryArgs:   []driver.Value{1},
			deleteAnimePictureQueryResult: sqlmock.NewResult(0, 1),
			deleteAnimeRelatedCalled:      true,
			deleteAnimeRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1 or anime_id2 = $2`,
			deleteAnimeRelatedQueryArgs:   []driver.Value{1, 1},
			deleteAnimeRelatedQueryResult: nil,
			deleteAnimeRelatedQueryError:  errDummy,
			rollbackCalled:                true,
			expectedCode:                  http.StatusInternalServerError,
			expectedError:                 errors.ErrInternalDB,
		},
		{
			name:                          "error-delete-anime-studio",
			param:                         1,
			deleteAnimeCalled:             true,
			deleteAnimeQuery:              `UPDATE "anime" SET "deleted_at"=$1 WHERE id = $2 AND "anime"."deleted_at" IS NULL`,
			deleteAnimeQueryArgs:          []driver.Value{sqlmock.AnyArg(), 1},
			deleteAnimeQueryResult:        sqlmock.NewResult(0, 1),
			deleteAnimeGenreCalled:        true,
			deleteAnimeGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteAnimeGenreQueryArgs:     []driver.Value{1},
			deleteAnimeGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteAnimePictureCalled:      true,
			deleteAnimePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deleteAnimePictureQueryArgs:   []driver.Value{1},
			deleteAnimePictureQueryResult: sqlmock.NewResult(0, 1),
			deleteAnimeRelatedCalled:      true,
			deleteAnimeRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1 or anime_id2 = $2`,
			deleteAnimeRelatedQueryArgs:   []driver.Value{1, 1},
			deleteAnimeRelatedQueryResult: sqlmock.NewResult(0, 1),
			deleteAnimeStudioCalled:       true,
			deleteAnimeStudioQuery:        `DELETE FROM "anime_studio" WHERE anime_id = $1`,
			deleteAnimeStudioQueryArgs:    []driver.Value{1},
			deleteAnimeStudioQueryResult:  nil,
			deleteAnimeStudioQueryError:   errDummy,
			rollbackCalled:                true,
			expectedCode:                  http.StatusInternalServerError,
			expectedError:                 errors.ErrInternalDB,
		},
		{
			name:                          "error-delete-anime-history",
			param:                         1,
			deleteAnimeCalled:             true,
			deleteAnimeQuery:              `UPDATE "anime" SET "deleted_at"=$1 WHERE id = $2 AND "anime"."deleted_at" IS NULL`,
			deleteAnimeQueryArgs:          []driver.Value{sqlmock.AnyArg(), 1},
			deleteAnimeQueryResult:        sqlmock.NewResult(0, 1),
			deleteAnimeGenreCalled:        true,
			deleteAnimeGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteAnimeGenreQueryArgs:     []driver.Value{1},
			deleteAnimeGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteAnimePictureCalled:      true,
			deleteAnimePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deleteAnimePictureQueryArgs:   []driver.Value{1},
			deleteAnimePictureQueryResult: sqlmock.NewResult(0, 1),
			deleteAnimeRelatedCalled:      true,
			deleteAnimeRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1 or anime_id2 = $2`,
			deleteAnimeRelatedQueryArgs:   []driver.Value{1, 1},
			deleteAnimeRelatedQueryResult: sqlmock.NewResult(0, 1),
			deleteAnimeStudioCalled:       true,
			deleteAnimeStudioQuery:        `DELETE FROM "anime_studio" WHERE anime_id = $1`,
			deleteAnimeStudioQueryArgs:    []driver.Value{1},
			deleteAnimeStudioQueryResult:  sqlmock.NewResult(0, 1),
			deleteAnimeHistoryCalled:      true,
			deleteAnimeHistoryQuery:       `DELETE FROM "anime_stats_history" WHERE anime_id = $1`,
			deleteAnimeHistoryQueryArgs:   []driver.Value{1},
			deleteAnimeHistoryQueryResult: nil,
			deleteAnimeHistoryQueryError:  errDummy,
			rollbackCalled:                true,
			expectedCode:                  http.StatusInternalServerError,
			expectedError:                 errors.ErrInternalDB,
		},
		{
			name:                          "error-delete-commit",
			param:                         1,
			deleteAnimeCalled:             true,
			deleteAnimeQuery:              `UPDATE "anime" SET "deleted_at"=$1 WHERE id = $2 AND "anime"."deleted_at" IS NULL`,
			deleteAnimeQueryArgs:          []driver.Value{sqlmock.AnyArg(), 1},
			deleteAnimeQueryResult:        sqlmock.NewResult(0, 1),
			deleteAnimeGenreCalled:        true,
			deleteAnimeGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteAnimeGenreQueryArgs:     []driver.Value{1},
			deleteAnimeGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteAnimePictureCalled:      true,
			deleteAnimePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deleteAnimePictureQueryArgs:   []driver.Value{1},
			deleteAnimePictureQueryResult: sqlmock.NewResult(0, 1),
			deleteAnimeRelatedCalled:      true,
			deleteAnimeRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1 or anime_id2 = $2`,
			deleteAnimeRelatedQueryArgs:   []driver.Value{1, 1},
			deleteAnimeRelatedQueryResult: sqlmock.NewResult(0, 1),
			deleteAnimeStudioCalled:       true,
			deleteAnimeStudioQuery:        `DELETE FROM "anime_studio" WHERE anime_id = $1`,
			deleteAnimeStudioQueryArgs:    []driver.Value{1},
			deleteAnimeStudioQueryResult:  sqlmock.NewResult(0, 1),
			deleteAnimeHistoryCalled:      true,
			deleteAnimeHistoryQuery:       `DELETE FROM "anime_stats_history" WHERE anime_id = $1`,
			deleteAnimeHistoryQueryArgs:   []driver.Value{1},
			deleteAnimeHistoryQueryResult: sqlmock.NewResult(0, 1),
			commitCalled:                  true,
			commitError:                   errDummy,
			expectedCode:                  http.StatusInternalServerError,
			expectedError:                 errors.ErrInternalDB,
		},
		{
			name:                          "ok",
			param:                         1,
			deleteAnimeCalled:             true,
			deleteAnimeQuery:              `UPDATE "anime" SET "deleted_at"=$1 WHERE id = $2 AND "anime"."deleted_at" IS NULL`,
			deleteAnimeQueryArgs:          []driver.Value{sqlmock.AnyArg(), 1},
			deleteAnimeQueryResult:        sqlmock.NewResult(0, 1),
			deleteAnimeGenreCalled:        true,
			deleteAnimeGenreQuery:         `DELETE FROM "anime_genre" WHERE anime_id = $1`,
			deleteAnimeGenreQueryArgs:     []driver.Value{1},
			deleteAnimeGenreQueryResult:   sqlmock.NewResult(0, 1),
			deleteAnimePictureCalled:      true,
			deleteAnimePictureQuery:       `DELETE FROM "anime_picture" WHERE anime_id = $1`,
			deleteAnimePictureQueryArgs:   []driver.Value{1},
			deleteAnimePictureQueryResult: sqlmock.NewResult(0, 1),
			deleteAnimeRelatedCalled:      true,
			deleteAnimeRelatedQuery:       `DELETE FROM "anime_related" WHERE anime_id1 = $1 or anime_id2 = $2`,
			deleteAnimeRelatedQueryArgs:   []driver.Value{1, 1},
			deleteAnimeRelatedQueryResult: sqlmock.NewResult(0, 1),
			deleteAnimeStudioCalled:       true,
			deleteAnimeStudioQuery:        `DELETE FROM "anime_studio" WHERE anime_id = $1`,
			deleteAnimeStudioQueryArgs:    []driver.Value{1},
			deleteAnimeStudioQueryResult:  sqlmock.NewResult(0, 1),
			deleteAnimeHistoryCalled:      true,
			deleteAnimeHistoryQuery:       `DELETE FROM "anime_stats_history" WHERE anime_id = $1`,
			deleteAnimeHistoryQueryArgs:   []driver.Value{1},
			deleteAnimeHistoryQueryResult: sqlmock.NewResult(0, 1),
			commitCalled:                  true,
			expectedCode:                  http.StatusOK,
			expectedError:                 nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectBegin().WillReturnError(test.beginError)

			if test.deleteAnimeCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.deleteAnimeQuery)).
					WithArgs(test.deleteAnimeQueryArgs...).
					WillReturnResult(test.deleteAnimeQueryResult).
					WillReturnError(test.deleteAnimeQueryError)
			}

			if test.deleteAnimeGenreCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.deleteAnimeGenreQuery)).
					WithArgs(test.deleteAnimeGenreQueryArgs...).
					WillReturnResult(test.deleteAnimeGenreQueryResult).
					WillReturnError(test.deleteAnimeGenreQueryError)
			}

			if test.deleteAnimePictureCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.deleteAnimePictureQuery)).
					WithArgs(test.deleteAnimePictureQueryArgs...).
					WillReturnResult(test.deleteAnimePictureQueryResult).
					WillReturnError(test.deleteAnimePictureQueryError)
			}

			if test.deleteAnimeRelatedCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.deleteAnimeRelatedQuery)).
					WithArgs(test.deleteAnimeRelatedQueryArgs...).
					WillReturnResult(test.deleteAnimeRelatedQueryResult).
					WillReturnError(test.deleteAnimeRelatedQueryError)
			}

			if test.deleteAnimeStudioCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.deleteAnimeStudioQuery)).
					WithArgs(test.deleteAnimeStudioQueryArgs...).
					WillReturnResult(test.deleteAnimeStudioQueryResult).
					WillReturnError(test.deleteAnimeStudioQueryError)
			}

			if test.deleteAnimeHistoryCalled {
				suite.dbMock.ExpectExec(regexp.QuoteMeta(test.deleteAnimeHistoryQuery)).
					WithArgs(test.deleteAnimeHistoryQueryArgs...).
					WillReturnResult(test.deleteAnimeHistoryQueryResult).
					WillReturnError(test.deleteAnimeHistoryQueryError)
			}

			if test.rollbackCalled {
				suite.dbMock.ExpectRollback()
			}

			if test.commitCalled {
				suite.dbMock.ExpectCommit().WillReturnError(test.commitError)
			}

			code, err := suite.sql.DeleteByID(ctx, test.param)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}

func (suite *testSuite) TestGetHistories() {
	ctx := context.Background()

	startDate := suite.now
	endDate := suite.now.Add(time.Hour)

	tests := []struct {
		name          string
		param         entity.GetHistoriesRequest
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
			param: entity.GetHistoriesRequest{
				AnimeID:   1,
				StartDate: &startDate,
				EndDate:   &endDate,
				Group:     entity.Yearly,
			},
			query:         `SELECT round(avg(mean),2) as mean,floor(avg(rank)) as rank,floor(avg(popularity)) as popularity,floor(avg(member)) as member,floor(avg(voter)) as voter,floor(avg(user_watching)) as user_watching,floor(avg(user_completed)) as user_completed,floor(avg(user_on_hold)) as user_on_hold,floor(avg(user_dropped)) as user_dropped,floor(avg(user_planned)) as user_planned,EXTRACT(YEAR FROM created_at) as year FROM "anime_stats_history" WHERE anime_id = $1 AND created_at >= $2 AND created_at <= $3 GROUP BY EXTRACT(YEAR FROM created_at) ORDER BY year asc`,
			queryArgs:     []driver.Value{1, startDate, endDate},
			queryReturn:   []*sqlmock.Rows{},
			queryError:    errDummy,
			expectedData:  nil,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalDB,
		},
		{
			name: "ok-yearly",
			param: entity.GetHistoriesRequest{
				AnimeID:   1,
				StartDate: &startDate,
				EndDate:   &endDate,
				Group:     entity.Yearly,
			},
			query:         `SELECT round(avg(mean),2) as mean,floor(avg(rank)) as rank,floor(avg(popularity)) as popularity,floor(avg(member)) as member,floor(avg(voter)) as voter,floor(avg(user_watching)) as user_watching,floor(avg(user_completed)) as user_completed,floor(avg(user_on_hold)) as user_on_hold,floor(avg(user_dropped)) as user_dropped,floor(avg(user_planned)) as user_planned,EXTRACT(YEAR FROM created_at) as year FROM "anime_stats_history" WHERE anime_id = $1 AND created_at >= $2 AND created_at <= $3 GROUP BY EXTRACT(YEAR FROM created_at) ORDER BY year asc`,
			queryArgs:     []driver.Value{1, startDate, endDate},
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"rank"}).AddRow(1)},
			queryError:    nil,
			expectedData:  []entity.History{{Rank: 1}},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
		{
			name: "ok-monthly",
			param: entity.GetHistoriesRequest{
				AnimeID:   1,
				StartDate: &startDate,
				EndDate:   &endDate,
				Group:     entity.Monthly,
			},
			query:         `SELECT round(avg(mean),2) as mean,floor(avg(rank)) as rank,floor(avg(popularity)) as popularity,floor(avg(member)) as member,floor(avg(voter)) as voter,floor(avg(user_watching)) as user_watching,floor(avg(user_completed)) as user_completed,floor(avg(user_on_hold)) as user_on_hold,floor(avg(user_dropped)) as user_dropped,floor(avg(user_planned)) as user_planned,EXTRACT(YEAR FROM created_at) as year, EXTRACT(MONTH FROM created_at) as month FROM "anime_stats_history" WHERE anime_id = $1 AND created_at >= $2 AND created_at <= $3 GROUP BY EXTRACT(YEAR FROM created_at), EXTRACT(MONTH FROM created_at) ORDER BY year asc, month asc`,
			queryArgs:     []driver.Value{1, startDate, endDate},
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"rank"}).AddRow(1)},
			queryError:    nil,
			expectedData:  []entity.History{{Rank: 1}},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
		{
			name: "ok-weekly",
			param: entity.GetHistoriesRequest{
				AnimeID:   1,
				StartDate: &startDate,
				EndDate:   &endDate,
				Group:     entity.Weekly,
			},
			query:         `SELECT round(avg(mean),2) as mean,floor(avg(rank)) as rank,floor(avg(popularity)) as popularity,floor(avg(member)) as member,floor(avg(voter)) as voter,floor(avg(user_watching)) as user_watching,floor(avg(user_completed)) as user_completed,floor(avg(user_on_hold)) as user_on_hold,floor(avg(user_dropped)) as user_dropped,floor(avg(user_planned)) as user_planned,EXTRACT(YEAR FROM created_at) as year, EXTRACT(MONTH FROM created_at) as month, FLOOR((EXTRACT(DAY FROM created_at) - 1) / 7) + 1 as week FROM "anime_stats_history" WHERE anime_id = $1 AND created_at >= $2 AND created_at <= $3 GROUP BY EXTRACT(YEAR FROM created_at), EXTRACT(MONTH FROM created_at), FLOOR((EXTRACT(DAY FROM created_at) - 1) / 7) + 1 ORDER BY year asc, month asc, week asc`,
			queryArgs:     []driver.Value{1, startDate, endDate},
			queryReturn:   []*sqlmock.Rows{sqlmock.NewRows([]string{"rank"}).AddRow(1)},
			queryError:    nil,
			expectedData:  []entity.History{{Rank: 1}},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.dbMock.ExpectQuery(regexp.QuoteMeta(test.query)).
				WillReturnRows(test.queryReturn...).
				WillReturnError(test.queryError)

			data, code, err := suite.sql.GetHistories(ctx, test.param)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
			suite.Nil(suite.dbMock.ExpectationsWereMet())
		})
	}
}
