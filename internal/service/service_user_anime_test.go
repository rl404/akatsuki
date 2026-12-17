package service_test

import (
	"context"
	"net/http"
	"time"

	animeEntity "github.com/rl404/akatsuki/internal/domain/anime/entity"
	"github.com/rl404/akatsuki/internal/domain/user_anime/entity"
	"github.com/rl404/akatsuki/internal/errors"
	"github.com/rl404/akatsuki/internal/service"
)

func (suite *testSuite) TestGetUserAnime() {
	ctx := context.Background()
	now := time.Now()

	tests := []struct {
		name               string
		data               service.GetUserAnimeRequest
		userAnimeCalled    bool
		userAnimeReturn    []interface{}
		publishCalled      bool
		publishReturn      []interface{}
		expectedData       []service.UserAnime
		expectedPagination *service.Pagination
		expectedCode       int
		expectedError      error
	}{
		{
			name:          "error-validate",
			data:          service.GetUserAnimeRequest{},
			expectedCode:  http.StatusBadRequest,
			expectedError: errors.ErrRequiredField("username"),
		},
		{
			name: "error-get",
			data: service.GetUserAnimeRequest{
				Username: "rl404",
			},
			userAnimeCalled: true,
			userAnimeReturn: []interface{}{nil, 0, http.StatusInternalServerError, errDummy},
			expectedCode:    http.StatusInternalServerError,
			expectedError:   errDummy,
		},
		{
			name: "error-publish",
			data: service.GetUserAnimeRequest{
				Username: "rl404",
			},
			userAnimeCalled: true,
			userAnimeReturn: []interface{}{nil, 0, http.StatusOK, nil},
			publishCalled:   true,
			publishReturn:   []interface{}{errDummy},
			expectedCode:    http.StatusInternalServerError,
			expectedError:   errDummy,
		},
		{
			name: "ok-publish",
			data: service.GetUserAnimeRequest{
				Username: "rl404",
			},
			userAnimeCalled: true,
			userAnimeReturn: []interface{}{nil, 0, http.StatusOK, nil},
			publishCalled:   true,
			publishReturn:   []interface{}{nil},
			expectedCode:    http.StatusAccepted,
			expectedError:   nil,
		},
		{
			name: "ok",
			data: service.GetUserAnimeRequest{
				Username: "rl404",
			},
			userAnimeCalled: true,
			userAnimeReturn: []interface{}{[]*entity.UserAnime{{
				AnimeID:   1,
				Status:    entity.StatusCompleted,
				Score:     2,
				Episode:   3,
				Tags:      []string{"tag"},
				Comment:   "comment",
				UpdatedAt: now,
			}}, 1, http.StatusOK, nil},
			expectedData: []service.UserAnime{{
				AnimeID:   1,
				Status:    entity.StatusCompleted,
				Score:     2,
				Episode:   3,
				Tags:      []string{"tag"},
				Comment:   "comment",
				UpdatedAt: now,
			}},
			expectedPagination: &service.Pagination{
				Page:  1,
				Limit: 20,
				Total: 1,
			},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			if test.userAnimeCalled {
				suite.userAnimeMock.On("Get", ctx, entity.GetUserAnimeRequest{
					Username: "rl404",
					Page:     1,
					Limit:    20,
				}).Return(test.userAnimeReturn...).Once()
			}

			if test.publishCalled {
				suite.publisherMock.On("PublishParseUserAnime", ctx, "rl404", "", false).Return(test.publishReturn...).Once()
			}

			data, pagination, code, err := suite.service.GetUserAnime(ctx, test.data)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedPagination, pagination)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestGetUserAnimeRelations() {
	ctx := context.Background()

	tests := []struct {
		name                   string
		data                   service.GetUserAnimeRelationsRequest
		userAnimeGetCalled     bool
		userAnimeGetReturn     []interface{}
		publishCalled          bool
		publishError           error
		animeGetRelated1Called bool
		animeGetRelated1Return []interface{}
		animeGetRelated2Called bool
		animeGetRelated2Return []interface{}
		animeGetCalled         bool
		animeGetReturn         []interface{}
		expectedData           *service.UserAnimeRelation
		expectedCode           int
		expectedError          error
	}{
		{
			name:          "error-validate",
			data:          service.GetUserAnimeRelationsRequest{},
			expectedData:  nil,
			expectedCode:  http.StatusBadRequest,
			expectedError: errors.ErrRequiredField("username"),
		},
		{
			name:               "error-user-anime-get",
			data:               service.GetUserAnimeRelationsRequest{Username: "rl404"},
			userAnimeGetCalled: true,
			userAnimeGetReturn: []interface{}{nil, 0, http.StatusInternalServerError, errDummy},
			expectedData:       nil,
			expectedCode:       http.StatusInternalServerError,
			expectedError:      errDummy,
		},
		{
			name:               "error-publish",
			data:               service.GetUserAnimeRelationsRequest{Username: "rl404"},
			userAnimeGetCalled: true,
			userAnimeGetReturn: []interface{}{[]*entity.UserAnime{}, 0, http.StatusOK, nil},
			publishCalled:      true,
			publishError:       errDummy,
			expectedData:       nil,
			expectedCode:       http.StatusInternalServerError,
			expectedError:      errDummy,
		},
		{
			name:               "ok-publish",
			data:               service.GetUserAnimeRelationsRequest{Username: "rl404"},
			userAnimeGetCalled: true,
			userAnimeGetReturn: []interface{}{[]*entity.UserAnime{}, 0, http.StatusOK, nil},
			publishCalled:      true,
			publishError:       nil,
			expectedData:       nil,
			expectedCode:       http.StatusAccepted,
			expectedError:      nil,
		},
		{
			name:                   "error-anime-get-related",
			data:                   service.GetUserAnimeRelationsRequest{Username: "rl404"},
			userAnimeGetCalled:     true,
			userAnimeGetReturn:     []interface{}{[]*entity.UserAnime{{AnimeID: 1}}, 1, http.StatusOK, nil},
			animeGetRelated1Called: true,
			animeGetRelated1Return: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedData:           nil,
			expectedCode:           http.StatusInternalServerError,
			expectedError:          errDummy,
		},
		{
			name:                   "error-anime-get",
			data:                   service.GetUserAnimeRelationsRequest{Username: "rl404"},
			userAnimeGetCalled:     true,
			userAnimeGetReturn:     []interface{}{[]*entity.UserAnime{{AnimeID: 1}}, 1, http.StatusOK, nil},
			animeGetRelated1Called: true,
			animeGetRelated1Return: []interface{}{[]*animeEntity.AnimeRelated{{AnimeID1: 1, AnimeID2: 2}}, http.StatusOK, nil},
			animeGetRelated2Called: true,
			animeGetRelated2Return: []interface{}{[]*animeEntity.AnimeRelated{{AnimeID1: 2, AnimeID2: 1}}, http.StatusOK, nil},
			animeGetCalled:         true,
			animeGetReturn:         []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedData:           nil,
			expectedCode:           http.StatusInternalServerError,
			expectedError:          errDummy,
		},
		{
			name:               "ok",
			data:               service.GetUserAnimeRelationsRequest{Username: "rl404"},
			userAnimeGetCalled: true,
			userAnimeGetReturn: []interface{}{[]*entity.UserAnime{{
				AnimeID: 1,
				Status:  entity.StatusCompleted,
				Score:   2,
				Episode: 3,
			}}, 1, http.StatusOK, nil},
			animeGetRelated1Called: true,
			animeGetRelated1Return: []interface{}{[]*animeEntity.AnimeRelated{{
				AnimeID1: 1,
				AnimeID2: 2,
				Relation: animeEntity.RelationAdaptation,
			}}, http.StatusOK, nil},
			animeGetRelated2Called: true,
			animeGetRelated2Return: []interface{}{[]*animeEntity.AnimeRelated{{
				AnimeID1: 2,
				AnimeID2: 1,
				Relation: animeEntity.RelationCharacter,
			}}, http.StatusOK, nil},
			animeGetCalled: true,
			animeGetReturn: []interface{}{[]*animeEntity.Anime{
				{
					ID:        1,
					Title:     "title1",
					Status:    animeEntity.StatusFinished,
					Mean:      2,
					Type:      animeEntity.TypeMovie,
					Source:    animeEntity.SourceBook,
					StartDate: animeEntity.Date{Year: 2020},
					Episode:   animeEntity.Episode{Count: 3, Duration: 4},
					Season:    animeEntity.SeasonYear{Year: 2021, Season: animeEntity.SeasonFall},
				},
				{
					ID:        2,
					Title:     "title2",
					Status:    animeEntity.StatusNotYet,
					Mean:      3,
					Type:      animeEntity.TypeMusic,
					Source:    animeEntity.SourceCardGame,
					StartDate: animeEntity.Date{Year: 2021},
					Episode:   animeEntity.Episode{Count: 4, Duration: 5},
					Season:    animeEntity.SeasonYear{Year: 2022, Season: animeEntity.SeasonSummer},
				},
			}, http.StatusOK, nil},
			expectedData: &service.UserAnimeRelation{
				Nodes: []service.UserAnimeRelationNode{
					{
						AnimeID:          1,
						Title:            "title1",
						Status:           animeEntity.StatusFinished,
						Score:            2,
						Type:             animeEntity.TypeMovie,
						Source:           animeEntity.SourceBook,
						StartYear:        2020,
						EpisodeCount:     3,
						EpisodeDuration:  4,
						Season:           animeEntity.SeasonFall,
						SeasonYear:       2021,
						UserAnimeStatus:  entity.StatusCompleted,
						UserAnimeScore:   2,
						UserEpisodeCount: 3,
					},
					{
						AnimeID:         2,
						Title:           "title2",
						Status:          animeEntity.StatusNotYet,
						Score:           3,
						Type:            animeEntity.TypeMusic,
						Source:          animeEntity.SourceCardGame,
						StartYear:       2021,
						EpisodeCount:    4,
						EpisodeDuration: 5,
						Season:          animeEntity.SeasonSummer,
						SeasonYear:      2022,
					},
				},
				Links: []service.UserAnimeRelationLink{
					{
						AnimeID1: 1,
						AnimeID2: 2,
						Relation: animeEntity.RelationAdaptation,
					},
					{
						AnimeID1: 2,
						AnimeID2: 1,
						Relation: animeEntity.RelationCharacter,
					},
				},
			},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			if test.userAnimeGetCalled {
				suite.userAnimeMock.On("Get", ctx, entity.GetUserAnimeRequest{
					Username: "rl404",
					Page:     1,
					Limit:    -1,
				}).Return(test.userAnimeGetReturn...).Once()
			}

			if test.publishCalled {
				suite.publisherMock.On("PublishParseUserAnime", ctx, "rl404", "", false).Return(test.publishError).Once()
			}

			if test.animeGetRelated1Called {
				suite.animeMock.On("GetRelatedByIDs", ctx, []int64{1}).Return(test.animeGetRelated1Return...).Once()
			}

			if test.animeGetRelated2Called {
				suite.animeMock.On("GetRelatedByIDs", ctx, []int64{2}).Return(test.animeGetRelated2Return...).Once()
			}

			if test.animeGetCalled {
				suite.animeMock.On("GetByIDs", ctx, []int64{1, 2}).Return(test.animeGetReturn...).Once()
			}

			data, code, err := suite.service.GetUserAnimeRelations(ctx, test.data)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}
