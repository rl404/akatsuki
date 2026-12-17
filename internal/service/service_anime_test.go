package service_test

import (
	"context"
	"net/http"
	"time"

	"github.com/rl404/akatsuki/internal/domain/anime/entity"
	entityGenre "github.com/rl404/akatsuki/internal/domain/genre/entity"
	entityStudio "github.com/rl404/akatsuki/internal/domain/studio/entity"
	"github.com/rl404/akatsuki/internal/errors"
	"github.com/rl404/akatsuki/internal/service"
)

func (suite *testSuite) TestGetAnime() {
	ctx := context.Background()

	tests := []struct {
		name               string
		param              service.GetAnimeRequest
		repoCalled         bool
		repoParams         []interface{}
		repoReturn         []interface{}
		expectedReturn     []service.Anime
		expectedPagination *service.Pagination
		expectedCode       int
		expectedError      error
	}{
		{
			name:               "error-validate",
			param:              service.GetAnimeRequest{Type: "random"},
			expectedReturn:     nil,
			expectedPagination: nil,
			expectedCode:       http.StatusBadRequest,
			expectedError:      errors.ErrOneOfField("type", "TV/OVA/ONA/MOVIE/SPECIAL/MUSIC/CM/PV/TV_SPECIAL"),
		},
		{
			name:               "error-get",
			param:              service.GetAnimeRequest{},
			repoCalled:         true,
			repoParams:         []interface{}{ctx, entity.GetRequest{Sort: "RANK", Page: 1, Limit: 20}},
			repoReturn:         []interface{}{nil, 0, http.StatusInternalServerError, errDummy},
			expectedReturn:     nil,
			expectedPagination: nil,
			expectedCode:       http.StatusInternalServerError,
			expectedError:      errDummy,
		},
		{
			name:               "ok",
			param:              service.GetAnimeRequest{},
			repoCalled:         true,
			repoParams:         []interface{}{ctx, entity.GetRequest{Sort: "RANK", Page: 1, Limit: 20}},
			repoReturn:         []interface{}{[]*entity.Anime{{ID: 1}}, 1, http.StatusOK, nil},
			expectedReturn:     []service.Anime{{ID: 1, Genres: []service.AnimeGenre{}, Related: []service.AnimeRelated{}, Studios: []service.AnimeStudio{}}},
			expectedPagination: &service.Pagination{Page: 1, Limit: 20, Total: 1},
			expectedCode:       http.StatusOK,
			expectedError:      nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			if test.repoCalled {
				suite.animeMock.On("Get", test.repoParams...).Return(test.repoReturn...).Once()
			}

			data, pagination, code, err := suite.service.GetAnime(ctx, test.param)
			suite.Equal(test.expectedReturn, data)
			suite.Equal(test.expectedPagination, pagination)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestGetAnimeByID() {
	ctx := context.Background()

	tests := []struct {
		name                string
		param               service.GetAnimeByIDRequest
		repoEmptyIDCalled   bool
		repoEmptyIDParams   []interface{}
		repoEmptyIDReturn   []interface{}
		repoAnimeCalled     bool
		repoAnimeParams     []interface{}
		repoAnimeReturn     []interface{}
		repoPublisherCalled bool
		repoPublisherParams []interface{}
		repoPublisherReturn []interface{}
		repoGenreCalled     bool
		repoGenreParams     []interface{}
		repoGenreReturn     []interface{}
		repoRelatedCalled   bool
		repoRelatedParams   []interface{}
		repoRelatedReturn   []interface{}
		repoStudioCalled    bool
		repoStudioParams    []interface{}
		repoStudioReturn    []interface{}
		expectedReturn      *service.Anime
		expectedCode        int
		expectedError       error
	}{
		{
			name:           "error-validate",
			param:          service.GetAnimeByIDRequest{ID: -1},
			expectedReturn: nil,
			expectedCode:   http.StatusBadRequest,
			expectedError:  errors.ErrGTField("id", "0"),
		},
		{
			name:              "error-empty-id",
			param:             service.GetAnimeByIDRequest{ID: 1},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusInternalServerError, errDummy},
			expectedReturn:    nil,
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errDummy,
		},
		{
			name:              "empty-anime",
			param:             service.GetAnimeByIDRequest{ID: 1},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusOK, nil},
			expectedReturn:    nil,
			expectedCode:      http.StatusNotFound,
			expectedError:     errors.ErrAnimeNotFound,
		},
		{
			name:                "error-publisher",
			param:               service.GetAnimeByIDRequest{ID: 1},
			repoEmptyIDCalled:   true,
			repoEmptyIDParams:   []interface{}{ctx, int64(1)},
			repoEmptyIDReturn:   []interface{}{int64(0), http.StatusNotFound, errDummy},
			repoAnimeCalled:     true,
			repoAnimeParams:     []interface{}{ctx, int64(1)},
			repoAnimeReturn:     []interface{}{nil, http.StatusNotFound, errDummy},
			repoPublisherCalled: true,
			repoPublisherParams: []interface{}{ctx, int64(1), false},
			repoPublisherReturn: []interface{}{errDummy},
			expectedReturn:      nil,
			expectedCode:        http.StatusInternalServerError,
			expectedError:       errDummy,
		},
		{
			name:                "ok-publisher",
			param:               service.GetAnimeByIDRequest{ID: 1},
			repoEmptyIDCalled:   true,
			repoEmptyIDParams:   []interface{}{ctx, int64(1)},
			repoEmptyIDReturn:   []interface{}{int64(0), http.StatusNotFound, errDummy},
			repoAnimeCalled:     true,
			repoAnimeParams:     []interface{}{ctx, int64(1)},
			repoAnimeReturn:     []interface{}{nil, http.StatusNotFound, errDummy},
			repoPublisherCalled: true,
			repoPublisherParams: []interface{}{ctx, int64(1), false},
			repoPublisherReturn: []interface{}{nil},
			expectedReturn:      nil,
			expectedCode:        http.StatusAccepted,
			expectedError:       nil,
		},
		{
			name:              "error-anime",
			param:             service.GetAnimeByIDRequest{ID: 1},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusNotFound, errDummy},
			repoAnimeCalled:   true,
			repoAnimeParams:   []interface{}{ctx, int64(1)},
			repoAnimeReturn:   []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedReturn:    nil,
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errDummy,
		},
		{
			name:              "error-genre",
			param:             service.GetAnimeByIDRequest{ID: 1},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusNotFound, errDummy},
			repoAnimeCalled:   true,
			repoAnimeParams:   []interface{}{ctx, int64(1)},
			repoAnimeReturn:   []interface{}{&entity.Anime{ID: 1, GenreIDs: []int64{2}}, http.StatusOK, nil},
			repoGenreCalled:   true,
			repoGenreParams:   []interface{}{ctx, []int64{2}},
			repoGenreReturn:   []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedReturn:    nil,
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errDummy,
		},
		{
			name:              "error-related",
			param:             service.GetAnimeByIDRequest{ID: 1},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusNotFound, errDummy},
			repoAnimeCalled:   true,
			repoAnimeParams:   []interface{}{ctx, int64(1)},
			repoAnimeReturn:   []interface{}{&entity.Anime{ID: 1, GenreIDs: []int64{2}, Related: []entity.Related{{ID: 3, Relation: entity.RelationAdaptation}}}, http.StatusOK, nil},
			repoGenreCalled:   true,
			repoGenreParams:   []interface{}{ctx, []int64{2}},
			repoGenreReturn:   []interface{}{[]*entityGenre.Genre{{ID: 2, Name: "genre"}}, http.StatusOK, nil},
			repoRelatedCalled: true,
			repoRelatedParams: []interface{}{ctx, []int64{3}},
			repoRelatedReturn: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedReturn:    nil,
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errDummy,
		},
		{
			name:              "error-studio",
			param:             service.GetAnimeByIDRequest{ID: 1},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusNotFound, errDummy},
			repoAnimeCalled:   true,
			repoAnimeParams:   []interface{}{ctx, int64(1)},
			repoAnimeReturn:   []interface{}{&entity.Anime{ID: 1, GenreIDs: []int64{2}, Related: []entity.Related{{ID: 3, Relation: entity.RelationAdaptation}}, StudioIDs: []int64{4}}, http.StatusOK, nil},
			repoGenreCalled:   true,
			repoGenreParams:   []interface{}{ctx, []int64{2}},
			repoGenreReturn:   []interface{}{[]*entityGenre.Genre{{ID: 2, Name: "genre"}}, http.StatusOK, nil},
			repoRelatedCalled: true,
			repoRelatedParams: []interface{}{ctx, []int64{3}},
			repoRelatedReturn: []interface{}{[]*entity.Anime{{ID: 3, Title: "title", Picture: "picture"}}, http.StatusOK, nil},
			repoStudioCalled:  true,
			repoStudioParams:  []interface{}{ctx, []int64{4}},
			repoStudioReturn:  []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedReturn:    nil,
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errDummy,
		},
		{
			name:              "ok",
			param:             service.GetAnimeByIDRequest{ID: 1},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusNotFound, errDummy},
			repoAnimeCalled:   true,
			repoAnimeParams:   []interface{}{ctx, int64(1)},
			repoAnimeReturn: []interface{}{&entity.Anime{
				ID:    1,
				Title: "title",
				AlternativeTitle: entity.AlternativeTitle{
					Synonyms: []string{"synonym"},
					English:  "english",
					Japanese: "japanese",
				},
				Picture: "picture",
				StartDate: entity.Date{
					Day:   1,
					Month: 2,
					Year:  2020,
				},
				EndDate: entity.Date{
					Day:   3,
					Month: 4,
					Year:  2021,
				},
				Synopsis:   "synopsis",
				Background: "background",
				NSFW:       true,
				Type:       entity.TypeCM,
				Status:     entity.StatusFinished,
				Episode: entity.Episode{
					Count:    5,
					Duration: 6,
				},
				Season: entity.SeasonYear{
					Season: entity.SeasonFall,
					Year:   2020,
				},
				Broadcast: entity.Broadcast{
					Day:  entity.DayFriday,
					Time: "02:00",
				},
				Source:     entity.Source4Koma,
				Rating:     entity.RatingG,
				Mean:       7,
				Rank:       8,
				Popularity: 9,
				Member:     10,
				Voter:      11,
				Stats: entity.Stats{
					Status: entity.StatsStatus{
						Watching:  12,
						Completed: 13,
						OnHold:    14,
						Dropped:   15,
						Planned:   16,
					},
				},
				Pictures: []string{"pictures"},
				GenreIDs: []int64{2},
				Related: []entity.Related{{
					ID:       3,
					Relation: entity.RelationAdaptation,
				}},
				StudioIDs: []int64{4}}, http.StatusOK, nil},
			repoGenreCalled:   true,
			repoGenreParams:   []interface{}{ctx, []int64{2}},
			repoGenreReturn:   []interface{}{[]*entityGenre.Genre{{ID: 2, Name: "genre"}}, http.StatusOK, nil},
			repoRelatedCalled: true,
			repoRelatedParams: []interface{}{ctx, []int64{3}},
			repoRelatedReturn: []interface{}{[]*entity.Anime{{ID: 3, Title: "title", Picture: "picture"}}, http.StatusOK, nil},
			repoStudioCalled:  true,
			repoStudioParams:  []interface{}{ctx, []int64{4}},
			repoStudioReturn:  []interface{}{[]*entityStudio.Studio{{ID: 4, Name: "studio"}}, http.StatusOK, nil},
			expectedReturn: &service.Anime{
				ID:    1,
				Title: "title",
				AlternativeTitles: service.AlternativeTitle{
					Synonyms: []string{"synonym"},
					English:  "english",
					Japanese: "japanese",
				},
				Picture: "picture",
				StartDate: service.Date{
					Day:   1,
					Month: 2,
					Year:  2020,
				},
				EndDate: service.Date{
					Day:   3,
					Month: 4,
					Year:  2021,
				},
				Synopsis:   "synopsis",
				Background: "background",
				NSFW:       true,
				Type:       entity.TypeCM,
				Status:     entity.StatusFinished,
				Episode: service.Episode{
					Count:    5,
					Duration: 6,
				},
				Season: &service.Season{
					Season: entity.SeasonFall,
					Year:   2020,
				},
				Broadcast: &service.Broadcast{
					Day:  entity.DayFriday,
					Time: "02:00",
				},
				Source:     entity.Source4Koma,
				Rating:     entity.RatingG,
				Mean:       7,
				Rank:       8,
				Popularity: 9,
				Member:     10,
				Voter:      11,
				Stats: service.Stats{
					Status: service.StatsStatus{
						Watching:  12,
						Completed: 13,
						OnHold:    14,
						Dropped:   15,
						Planned:   16,
					},
				},
				Pictures: []string{"pictures"},
				Genres:   []service.AnimeGenre{{ID: 2, Name: "genre"}},
				Related:  []service.AnimeRelated{{ID: 3, Title: "title", Picture: "picture", Relation: entity.RelationAdaptation}},
				Studios:  []service.AnimeStudio{{ID: 4, Name: "studio"}},
			},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			if test.repoEmptyIDCalled {
				suite.emptyIDMock.On("Get", test.repoEmptyIDParams...).Return(test.repoEmptyIDReturn...).Once()
			}

			if test.repoAnimeCalled {
				suite.animeMock.On("GetByID", test.repoAnimeParams...).Return(test.repoAnimeReturn...).Once()
			}

			if test.repoPublisherCalled {
				suite.publisherMock.On("PublishParseAnime", test.repoPublisherParams...).Return(test.repoPublisherReturn...).Once()
			}

			if test.repoGenreCalled {
				suite.genreMock.On("GetByIDs", test.repoGenreParams...).Return(test.repoGenreReturn...).Once()
			}

			if test.repoRelatedCalled {
				suite.animeMock.On("GetByIDs", test.repoRelatedParams...).Return(test.repoRelatedReturn...).Once()
			}

			if test.repoStudioCalled {
				suite.studioMock.On("GetByIDs", test.repoStudioParams...).Return(test.repoStudioReturn...).Once()
			}

			data, code, err := suite.service.GetAnimeByID(ctx, test.param)
			suite.Equal(test.expectedReturn, data)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestGetAnimeHistoriesByID() {
	ctx := context.Background()
	now := time.Now()
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	yearStartDate := now.AddDate(-5, 0, 0)
	monthStartDate := now.AddDate(-1, 0, 0)
	weekStartDate := now.AddDate(0, -3, 0)
	endDate := now

	tests := []struct {
		name              string
		param             service.GetAnimeHistoriesRequest
		repoEmptyIDCalled bool
		repoEmptyIDParams []interface{}
		repoEmptyIDReturn []interface{}
		repoAnimeCalled   bool
		repoAnimeParams   []interface{}
		repoAnimeReturn   []interface{}
		expectedReturn    []service.AnimeHistory
		expectedCode      int
		expectedError     error
	}{
		{
			name:           "error-validate",
			param:          service.GetAnimeHistoriesRequest{},
			expectedReturn: nil,
			expectedCode:   http.StatusBadRequest,
			expectedError:  errors.ErrGTField("id", "0"),
		},
		{
			name:              "error-empty-id",
			param:             service.GetAnimeHistoriesRequest{ID: 1},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusInternalServerError, errDummy},
			expectedReturn:    nil,
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errDummy,
		},
		{
			name:              "empty-anime",
			param:             service.GetAnimeHistoriesRequest{ID: 1},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusOK, nil},
			expectedReturn:    nil,
			expectedCode:      http.StatusNotFound,
			expectedError:     errors.ErrAnimeNotFound,
		},
		{
			name: "error-anime",
			param: service.GetAnimeHistoriesRequest{
				ID:        1,
				StartDate: monthStartDate.Format("2006-01-02"),
				EndDate:   endDate.Format("2006-01-02"),
				Group:     entity.Monthly,
			},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusNotFound, errDummy},
			repoAnimeCalled:   true,
			repoAnimeParams: []interface{}{ctx, entity.GetHistoriesRequest{
				AnimeID:   1,
				StartDate: &monthStartDate,
				EndDate:   &endDate,
				Group:     entity.Monthly,
			}},
			repoAnimeReturn: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedReturn:  nil,
			expectedCode:    http.StatusInternalServerError,
			expectedError:   errDummy,
		},
		{
			name: "ok-default-yearly",
			param: service.GetAnimeHistoriesRequest{
				ID:    1,
				Group: entity.Yearly,
			},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusNotFound, errDummy},
			repoAnimeCalled:   true,
			repoAnimeParams: []interface{}{ctx, entity.GetHistoriesRequest{
				AnimeID:   1,
				StartDate: &yearStartDate,
				EndDate:   &endDate,
				Group:     entity.Yearly,
			}},
			repoAnimeReturn: []interface{}{[]entity.History{{
				Year:          2026,
				Month:         1,
				Week:          2,
				Mean:          3,
				Rank:          4,
				Popularity:    5,
				Member:        6,
				Voter:         7,
				UserWatching:  8,
				UserCompleted: 9,
				UserOnHold:    10,
				UserDropped:   11,
				UserPlanned:   12,
			}}, http.StatusOK, nil},
			expectedReturn: []service.AnimeHistory{{
				Year:          2026,
				Month:         1,
				Week:          2,
				Mean:          3,
				Rank:          4,
				Popularity:    5,
				Member:        6,
				Voter:         7,
				UserWatching:  8,
				UserCompleted: 9,
				UserOnHold:    10,
				UserDropped:   11,
				UserPlanned:   12,
			}},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
		{
			name: "ok-default-monthly",
			param: service.GetAnimeHistoriesRequest{
				ID:    1,
				Group: entity.Monthly,
			},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusNotFound, errDummy},
			repoAnimeCalled:   true,
			repoAnimeParams: []interface{}{ctx, entity.GetHistoriesRequest{
				AnimeID:   1,
				StartDate: &monthStartDate,
				EndDate:   &endDate,
				Group:     entity.Monthly,
			}},
			repoAnimeReturn: []interface{}{[]entity.History{{
				Year:          2026,
				Month:         1,
				Week:          2,
				Mean:          3,
				Rank:          4,
				Popularity:    5,
				Member:        6,
				Voter:         7,
				UserWatching:  8,
				UserCompleted: 9,
				UserOnHold:    10,
				UserDropped:   11,
				UserPlanned:   12,
			}}, http.StatusOK, nil},
			expectedReturn: []service.AnimeHistory{{
				Year:          2026,
				Month:         1,
				Week:          2,
				Mean:          3,
				Rank:          4,
				Popularity:    5,
				Member:        6,
				Voter:         7,
				UserWatching:  8,
				UserCompleted: 9,
				UserOnHold:    10,
				UserDropped:   11,
				UserPlanned:   12,
			}},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
		{
			name: "ok-default-weekly",
			param: service.GetAnimeHistoriesRequest{
				ID:    1,
				Group: entity.Weekly,
			},
			repoEmptyIDCalled: true,
			repoEmptyIDParams: []interface{}{ctx, int64(1)},
			repoEmptyIDReturn: []interface{}{int64(0), http.StatusNotFound, errDummy},
			repoAnimeCalled:   true,
			repoAnimeParams: []interface{}{ctx, entity.GetHistoriesRequest{
				AnimeID:   1,
				StartDate: &weekStartDate,
				EndDate:   &endDate,
				Group:     entity.Weekly,
			}},
			repoAnimeReturn: []interface{}{[]entity.History{{
				Year:          2026,
				Month:         1,
				Week:          2,
				Mean:          3,
				Rank:          4,
				Popularity:    5,
				Member:        6,
				Voter:         7,
				UserWatching:  8,
				UserCompleted: 9,
				UserOnHold:    10,
				UserDropped:   11,
				UserPlanned:   12,
			}}, http.StatusOK, nil},
			expectedReturn: []service.AnimeHistory{{
				Year:          2026,
				Month:         1,
				Week:          2,
				Mean:          3,
				Rank:          4,
				Popularity:    5,
				Member:        6,
				Voter:         7,
				UserWatching:  8,
				UserCompleted: 9,
				UserOnHold:    10,
				UserDropped:   11,
				UserPlanned:   12,
			}},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			if test.repoEmptyIDCalled {
				suite.emptyIDMock.On("Get", test.repoEmptyIDParams...).Return(test.repoEmptyIDReturn...).Once()
			}

			if test.repoAnimeCalled {
				suite.animeMock.On("GetHistories", test.repoAnimeParams...).Return(test.repoAnimeReturn...).Once()
			}

			data, code, err := suite.service.GetAnimeHistoriesByID(ctx, test.param)
			suite.Equal(test.expectedReturn, data)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}
