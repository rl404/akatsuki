package service_test

import (
	"context"
	"net/http"

	animeEntity "github.com/rl404/akatsuki/internal/domain/anime/entity"
	genreEntity "github.com/rl404/akatsuki/internal/domain/genre/entity"
	malEntity "github.com/rl404/akatsuki/internal/domain/mal/entity"
	"github.com/rl404/akatsuki/internal/domain/publisher/entity"
	studioEntity "github.com/rl404/akatsuki/internal/domain/studio/entity"
	userEntity "github.com/rl404/akatsuki/internal/domain/user_anime/entity"
	"github.com/rl404/akatsuki/internal/errors"
	"github.com/rl404/nagato"
)

func (suite *testSuite) TestConsumeMessage() {
	suite.Run("error-type", func() {
		err := suite.service.ConsumeMessage(context.Background(), entity.Message{})
		suite.Equal(errors.ErrInvalidMessageType, err)
	})
}

func (suite *testSuite) TestConsumeParseAnime() {
	ctx := context.Background()

	tests := []struct {
		name                  string
		data                  entity.Message
		animeIsOldCalled      bool
		animeIsOldReturn      []interface{}
		emptyIDDeleteCalled   bool
		emptyIDDeleteReturn   []interface{}
		malGetAnimeCalled     bool
		malGetAnimeReturn     []interface{}
		emptyIDCreateCalled   bool
		emptyIDCreateReturn   []interface{}
		animeDeleteCalled     bool
		animeDeleteReturn     []interface{}
		userAnimeDeleteCalled bool
		userAnimeDeleteReturn []interface{}
		genreUpdateCalled     bool
		genreUpdateReturn     []interface{}
		studioUpdateCalled    bool
		studioUpdateReturn    []interface{}
		animeUpdateCalled     bool
		animeUpdateReturn     []interface{}
		publishAnimeCalled    bool
		publishAnimeReturn    []interface{}
		expectedError         error
	}{
		{
			name: "error-anime-is-old",
			data: entity.Message{
				Type: entity.TypeParseAnime,
				ID:   1,
			},
			animeIsOldCalled: true,
			animeIsOldReturn: []interface{}{false, 0, errDummy},
			expectedError:    errDummy,
		},
		{
			name: "ok-is-not-old",
			data: entity.Message{
				Type: entity.TypeParseAnime,
				ID:   1,
			},
			animeIsOldCalled: true,
			animeIsOldReturn: []interface{}{false, 0, nil},
			expectedError:    nil,
		},
		{
			name: "error-empty-id-delete",
			data: entity.Message{
				Type:   entity.TypeParseAnime,
				ID:     1,
				Forced: true,
			},
			emptyIDDeleteCalled: true,
			emptyIDDeleteReturn: []interface{}{0, errDummy},
			expectedError:       errDummy,
		},
		{
			name: "error-mal-get-anime",
			data: entity.Message{
				Type:   entity.TypeParseAnime,
				ID:     1,
				Forced: true,
			},
			emptyIDDeleteCalled: true,
			emptyIDDeleteReturn: []interface{}{0, nil},
			malGetAnimeCalled:   true,
			malGetAnimeReturn:   []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedError:       errDummy,
		},
		{
			name: "error-empty-id-create",
			data: entity.Message{
				Type:   entity.TypeParseAnime,
				ID:     1,
				Forced: true,
			},
			emptyIDDeleteCalled: true,
			emptyIDDeleteReturn: []interface{}{0, nil},
			malGetAnimeCalled:   true,
			malGetAnimeReturn:   []interface{}{nil, http.StatusNotFound, errDummy},
			emptyIDCreateCalled: true,
			emptyIDCreateReturn: []interface{}{http.StatusInternalServerError, errDummy},
			expectedError:       errDummy,
		},
		{
			name: "error-anime-delete",
			data: entity.Message{
				Type:   entity.TypeParseAnime,
				ID:     1,
				Forced: true,
			},
			emptyIDDeleteCalled: true,
			emptyIDDeleteReturn: []interface{}{0, nil},
			malGetAnimeCalled:   true,
			malGetAnimeReturn:   []interface{}{nil, http.StatusNotFound, errDummy},
			emptyIDCreateCalled: true,
			emptyIDCreateReturn: []interface{}{http.StatusOK, nil},
			animeDeleteCalled:   true,
			animeDeleteReturn:   []interface{}{http.StatusInternalServerError, errDummy},
			expectedError:       errDummy,
		},
		{
			name: "error-useranime-delete",
			data: entity.Message{
				Type:   entity.TypeParseAnime,
				ID:     1,
				Forced: true,
			},
			emptyIDDeleteCalled:   true,
			emptyIDDeleteReturn:   []interface{}{0, nil},
			malGetAnimeCalled:     true,
			malGetAnimeReturn:     []interface{}{nil, http.StatusNotFound, errDummy},
			emptyIDCreateCalled:   true,
			emptyIDCreateReturn:   []interface{}{http.StatusOK, nil},
			animeDeleteCalled:     true,
			animeDeleteReturn:     []interface{}{http.StatusOK, nil},
			userAnimeDeleteCalled: true,
			userAnimeDeleteReturn: []interface{}{http.StatusInternalServerError, errDummy},
			expectedError:         errDummy,
		},
		{
			name: "error-genre-update",
			data: entity.Message{
				Type:   entity.TypeParseAnime,
				ID:     1,
				Forced: true,
			},
			emptyIDDeleteCalled: true,
			emptyIDDeleteReturn: []interface{}{0, nil},
			malGetAnimeCalled:   true,
			malGetAnimeReturn: []interface{}{&nagato.Anime{
				Genres: []nagato.Genre{{ID: 1, Name: "action"}},
			}, http.StatusOK, nil},
			genreUpdateCalled: true,
			genreUpdateReturn: []interface{}{http.StatusInternalServerError, errDummy},
			expectedError:     errDummy,
		},
		{
			name: "error-studio-update",
			data: entity.Message{
				Type:   entity.TypeParseAnime,
				ID:     1,
				Forced: true,
			},
			emptyIDDeleteCalled: true,
			emptyIDDeleteReturn: []interface{}{0, nil},
			malGetAnimeCalled:   true,
			malGetAnimeReturn: []interface{}{&nagato.Anime{
				Studios: []nagato.Studio{{ID: 1, Name: "name"}},
			}, http.StatusOK, nil},
			studioUpdateCalled: true,
			studioUpdateReturn: []interface{}{http.StatusInternalServerError, errDummy},
			expectedError:      errDummy,
		},
		{
			name: "error-anime-update",
			data: entity.Message{
				Type:   entity.TypeParseAnime,
				ID:     1,
				Forced: true,
			},
			emptyIDDeleteCalled: true,
			emptyIDDeleteReturn: []interface{}{0, nil},
			malGetAnimeCalled:   true,
			malGetAnimeReturn: []interface{}{&nagato.Anime{
				ID:           1,
				RelatedAnime: []nagato.RelatedAnime{{Anime: nagato.Anime{ID: 2}}},
			}, http.StatusOK, nil},
			animeUpdateCalled: true,
			animeUpdateReturn: []interface{}{http.StatusInternalServerError, errDummy},
			expectedError:     errDummy,
		},
		{
			name: "error-publish-anime",
			data: entity.Message{
				Type:   entity.TypeParseAnime,
				ID:     1,
				Forced: true,
			},
			emptyIDDeleteCalled: true,
			emptyIDDeleteReturn: []interface{}{0, nil},
			malGetAnimeCalled:   true,
			malGetAnimeReturn: []interface{}{&nagato.Anime{
				ID:           1,
				RelatedAnime: []nagato.RelatedAnime{{Anime: nagato.Anime{ID: 2}}},
			}, http.StatusOK, nil},
			animeUpdateCalled:  true,
			animeUpdateReturn:  []interface{}{http.StatusOK, nil},
			publishAnimeCalled: true,
			publishAnimeReturn: []interface{}{errDummy},
			expectedError:      errDummy,
		},
		{
			name: "ok",
			data: entity.Message{
				Type:   entity.TypeParseAnime,
				ID:     1,
				Forced: true,
			},
			emptyIDDeleteCalled: true,
			emptyIDDeleteReturn: []interface{}{0, nil},
			malGetAnimeCalled:   true,
			malGetAnimeReturn: []interface{}{&nagato.Anime{
				ID:           1,
				RelatedAnime: []nagato.RelatedAnime{{Anime: nagato.Anime{ID: 2}}},
			}, http.StatusOK, nil},
			animeUpdateCalled:  true,
			animeUpdateReturn:  []interface{}{http.StatusOK, nil},
			publishAnimeCalled: true,
			publishAnimeReturn: []interface{}{nil},
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			if test.animeIsOldCalled {
				suite.animeMock.On("IsOld", ctx, test.data.ID).Return(test.animeIsOldReturn...).Once()
			}

			if test.emptyIDDeleteCalled {
				suite.emptyIDMock.On("Delete", ctx, test.data.ID).Return(test.emptyIDDeleteReturn...).Once()
			}

			if test.malGetAnimeCalled {
				suite.malMock.On("GetAnimeByID", ctx, int(test.data.ID)).Return(test.malGetAnimeReturn...).Once()
			}

			if test.emptyIDCreateCalled {
				suite.emptyIDMock.On("Create", ctx, test.data.ID).Return(test.emptyIDCreateReturn...).Once()
			}

			if test.animeDeleteCalled {
				suite.animeMock.On("DeleteByID", ctx, test.data.ID).Return(test.animeDeleteReturn...).Once()
			}

			if test.userAnimeDeleteCalled {
				suite.userAnimeMock.On("DeleteByAnimeID", ctx, test.data.ID).Return(test.userAnimeDeleteReturn...).Once()
			}

			if test.genreUpdateCalled {
				suite.genreMock.On("BatchUpdate", ctx, []genreEntity.Genre{{ID: 1, Name: "action"}}).Return(test.genreUpdateReturn...).Once()
			}

			if test.studioUpdateCalled {
				suite.studioMock.On("BatchUpdate", ctx, []studioEntity.Studio{{ID: 1, Name: "name"}}).Return(test.studioUpdateReturn...).Once()
			}

			if test.animeUpdateCalled {
				suite.animeMock.On("Update", ctx, animeEntity.Anime{
					ID:        1,
					GenreIDs:  make([]int64, 0),
					Pictures:  make([]string, 0),
					Related:   []animeEntity.Related{{ID: 2}},
					StudioIDs: make([]int64, 0),
				}).Return(test.animeUpdateReturn...).Once()
			}

			if test.publishAnimeCalled {
				suite.publisherMock.On("PublishParseAnime", ctx, int64(2), false).Return(test.publishAnimeReturn...).Once()
			}

			err := suite.service.ConsumeMessage(ctx, test.data)
			suite.ErrorIs(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestConsumeParseUserAnime() {
	ctx := context.Background()

	tests := []struct {
		name                      string
		data                      entity.Message
		userAnimeIsOldCalled      bool
		userAnimeIsOldReturn      []interface{}
		publishUserAnimeCalled    bool
		publishUserAnimeReturn    error
		malGetUserAnimeCalled     bool
		malGetUserAnimeReturn     []interface{}
		userAnimeDeleteCalled     bool
		userAnimeDeleteReturn     []interface{}
		userAnimeUpdateCalled     bool
		userAnimeUpdatedReturn    []interface{}
		publishAnimeCalled        bool
		publishAnimeReturn        []interface{}
		userAnimeDeleteListCalled bool
		userAnimeDeleteListReturn []interface{}
		expectedError             error
	}{
		{
			name: "error-user-anime-is-old",
			data: entity.Message{
				Type:     entity.TypeParseUserAnime,
				Username: "rl404",
			},
			userAnimeIsOldCalled: true,
			userAnimeIsOldReturn: []interface{}{true, 0, errDummy},
			expectedError:        errDummy,
		},
		{
			name: "ok-not-old",
			data: entity.Message{
				Type:     entity.TypeParseUserAnime,
				Username: "rl404",
			},
			userAnimeIsOldCalled: true,
			userAnimeIsOldReturn: []interface{}{false, 0, nil},
			expectedError:        nil,
		},
		{
			name: "error-publish-user-anime",
			data: entity.Message{
				Type:     entity.TypeParseUserAnime,
				Username: "rl404",
				Forced:   true,
			},
			publishUserAnimeCalled: true,
			publishUserAnimeReturn: errDummy,
			expectedError:          errDummy,
		},
		{
			name: "ok-publish-user-anime",
			data: entity.Message{
				Type:     entity.TypeParseUserAnime,
				Username: "rl404",
				Forced:   true,
			},
			publishUserAnimeCalled: true,
			publishUserAnimeReturn: nil,
			expectedError:          nil,
		},
		{
			name: "error-mal-get-user-anime",
			data: entity.Message{
				Type:     entity.TypeParseUserAnime,
				Username: "rl404",
				Status:   "watching",
				Forced:   true,
			},
			malGetUserAnimeCalled: true,
			malGetUserAnimeReturn: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedError:         errDummy,
		},
		{
			name: "error-user-anime-delete",
			data: entity.Message{
				Type:     entity.TypeParseUserAnime,
				Username: "rl404",
				Status:   "watching",
				Forced:   true,
			},
			malGetUserAnimeCalled: true,
			malGetUserAnimeReturn: []interface{}{nil, http.StatusNotFound, errDummy},
			userAnimeDeleteCalled: true,
			userAnimeDeleteReturn: []interface{}{http.StatusInternalServerError, errDummy},
			expectedError:         errDummy,
		},
		{
			name: "ok-user-anime-delete",
			data: entity.Message{
				Type:     entity.TypeParseUserAnime,
				Username: "rl404",
				Status:   "watching",
				Forced:   true,
			},
			malGetUserAnimeCalled: true,
			malGetUserAnimeReturn: []interface{}{nil, http.StatusNotFound, errDummy},
			userAnimeDeleteCalled: true,
			userAnimeDeleteReturn: []interface{}{http.StatusOK, nil},
			expectedError:         nil,
		},
		{
			name: "error-user-anime-update",
			data: entity.Message{
				Type:     entity.TypeParseUserAnime,
				Username: "rl404",
				Status:   "watching",
				Forced:   true,
			},
			malGetUserAnimeCalled:  true,
			malGetUserAnimeReturn:  []interface{}{[]nagato.UserAnime{{Anime: nagato.Anime{ID: 1}}}, http.StatusOK, nil},
			userAnimeUpdateCalled:  true,
			userAnimeUpdatedReturn: []interface{}{http.StatusInternalServerError, errDummy},
			expectedError:          errDummy,
		},
		{
			name: "error-publish-anime",
			data: entity.Message{
				Type:     entity.TypeParseUserAnime,
				Username: "rl404",
				Status:   "watching",
				Forced:   true,
			},
			malGetUserAnimeCalled:  true,
			malGetUserAnimeReturn:  []interface{}{[]nagato.UserAnime{{Anime: nagato.Anime{ID: 1}}}, http.StatusOK, nil},
			userAnimeUpdateCalled:  true,
			userAnimeUpdatedReturn: []interface{}{http.StatusOK, nil},
			publishAnimeCalled:     true,
			publishAnimeReturn:     []interface{}{errDummy},
			expectedError:          errDummy,
		},
		{
			name: "error-user-anime-delete-list",
			data: entity.Message{
				Type:     entity.TypeParseUserAnime,
				Username: "rl404",
				Status:   "watching",
				Forced:   true,
			},
			malGetUserAnimeCalled:     true,
			malGetUserAnimeReturn:     []interface{}{[]nagato.UserAnime{{Anime: nagato.Anime{ID: 1}}}, http.StatusOK, nil},
			userAnimeUpdateCalled:     true,
			userAnimeUpdatedReturn:    []interface{}{http.StatusOK, nil},
			publishAnimeCalled:        true,
			publishAnimeReturn:        []interface{}{nil},
			userAnimeDeleteListCalled: true,
			userAnimeDeleteListReturn: []interface{}{http.StatusInternalServerError, errDummy},
			expectedError:             errDummy,
		},
		{
			name: "ok",
			data: entity.Message{
				Type:     entity.TypeParseUserAnime,
				Username: "rl404",
				Status:   "watching",
				Forced:   true,
			},
			malGetUserAnimeCalled:     true,
			malGetUserAnimeReturn:     []interface{}{[]nagato.UserAnime{{Anime: nagato.Anime{ID: 1}}}, http.StatusOK, nil},
			userAnimeUpdateCalled:     true,
			userAnimeUpdatedReturn:    []interface{}{http.StatusOK, nil},
			publishAnimeCalled:        true,
			publishAnimeReturn:        []interface{}{nil},
			userAnimeDeleteListCalled: true,
			userAnimeDeleteListReturn: []interface{}{http.StatusOK, nil},
			expectedError:             nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			if test.userAnimeIsOldCalled {
				suite.userAnimeMock.On("IsOld", ctx, test.data.Username).Return(test.userAnimeIsOldReturn...).Once()
			}

			if test.publishUserAnimeCalled {
				suite.publisherMock.On("PublishParseUserAnime", ctx, test.data.Username, "watching", true).Return(test.publishUserAnimeReturn).Once()
				if test.publishUserAnimeReturn == nil {
					suite.publisherMock.On("PublishParseUserAnime", ctx, test.data.Username, "completed", true).Return(test.publishUserAnimeReturn).Once()
					suite.publisherMock.On("PublishParseUserAnime", ctx, test.data.Username, "on_hold", true).Return(test.publishUserAnimeReturn).Once()
					suite.publisherMock.On("PublishParseUserAnime", ctx, test.data.Username, "dropped", true).Return(test.publishUserAnimeReturn).Once()
					suite.publisherMock.On("PublishParseUserAnime", ctx, test.data.Username, "plan_to_watch", true).Return(test.publishUserAnimeReturn).Once()
				}
			}

			if test.malGetUserAnimeCalled {
				suite.malMock.On("GetUserAnime", ctx, malEntity.GetUserAnimeRequest{
					Username: "rl404",
					Status:   "watching",
					Limit:    501,
					Offset:   0,
				}).Return(test.malGetUserAnimeReturn...).Once()
			}

			if test.userAnimeDeleteCalled {
				suite.userAnimeMock.On("DeleteByUsername", ctx, test.data.Username).Return(test.userAnimeDeleteReturn...).Once()
			}

			if test.userAnimeUpdateCalled {
				suite.userAnimeMock.On("Update", ctx, userEntity.UserAnime{
					Username: "rl404",
					AnimeID:  1,
					Priority: userEntity.PriorityLow,
				}).Return(test.userAnimeUpdatedReturn...).Once()
			}

			if test.publishAnimeCalled {
				suite.publisherMock.On("PublishParseAnime", ctx, int64(1), false).Return(test.publishAnimeReturn...).Once()
			}

			if test.userAnimeDeleteListCalled {
				suite.userAnimeMock.On("DeleteNotInList", ctx, "rl404", []int64{1}, userEntity.StatusWatching).Return(test.userAnimeDeleteListReturn...).Once()
			}

			err := suite.service.ConsumeMessage(ctx, test.data)
			suite.ErrorIs(test.expectedError, err)
		})
	}
}
